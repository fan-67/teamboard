package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"teamboard/internal/events"
	"teamboard/internal/store"
)

const (
	qqOfficialTokenURL = "https://bots.qq.com/app/getAppAccessToken"
	qqOfficialAPIBase  = "https://api.sgroup.qq.com"
)

var errSSRFBlocked = errors.New("target blocked by SSRF policy")

// ChannelProvider defines a pluggable external notification channel backend.
type ChannelProvider interface {
	Type() string
	ValidateConfig(cfg map[string]string, allowPrivate bool) error
	Send(ctx context.Context, cfg map[string]string, ev events.Event) error
}

// ChannelNotifier routes events to active configured notification channels.
type ChannelNotifier struct {
	Store        store.NotifyStore
	Client       *http.Client
	AllowPrivate bool
	Logger       *slog.Logger

	mu        sync.RWMutex
	providers map[string]ChannelProvider
}

// NewChannelNotifier creates a ChannelNotifier with all built-in providers registered.
func NewChannelNotifier(st store.NotifyStore, allowPrivate bool, client *http.Client) *ChannelNotifier {
	cn := &ChannelNotifier{
		Store:        st,
		Client:       client,
		AllowPrivate: allowPrivate,
		Logger:       slog.Default(),
		providers:    make(map[string]ChannelProvider),
	}
	if cn.Client == nil {
		cn.Client = cn.defaultHTTPClient()
	}

	httpClientFn := cn.httpClient
	allowPrivateFn := func() bool { return cn.AllowPrivate }

	cn.RegisterProvider(&smtpProvider{})
	cn.RegisterProvider(&qqOneBotProvider{clientFn: httpClientFn, allowPrivateFn: allowPrivateFn})
	cn.RegisterProvider(&qqOfficialProvider{clientFn: httpClientFn, tokenURL: qqOfficialTokenURL, apiBase: qqOfficialAPIBase})
	cn.RegisterProvider(&feishuProvider{clientFn: httpClientFn, allowPrivateFn: allowPrivateFn})
	cn.RegisterProvider(&dingtalkProvider{clientFn: httpClientFn, allowPrivateFn: allowPrivateFn})
	cn.RegisterProvider(&wecomProvider{clientFn: httpClientFn, allowPrivateFn: allowPrivateFn})
	return cn
}

func (n *ChannelNotifier) Name() string { return "channels" }

// RegisterProvider registers or overrides a ChannelProvider by its Type().
func (n *ChannelNotifier) RegisterProvider(p ChannelProvider) {
	if p == nil {
		return
	}
	key := normalizeProvider(p.Type())
	if key == "" {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.providers == nil {
		n.providers = make(map[string]ChannelProvider)
	}
	n.providers[key] = p
}

// SupportedProviders returns the sorted list of registered provider names.
func (n *ChannelNotifier) SupportedProviders() []string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	out := make([]string, 0, len(n.providers))
	for k := range n.providers {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (n *ChannelNotifier) provider(name string) (ChannelProvider, bool) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	p, ok := n.providers[normalizeProvider(name)]
	return p, ok
}

func (n *ChannelNotifier) httpClient() *http.Client {
	if n.Client != nil {
		return n.Client
	}
	return n.defaultHTTPClient()
}

func (n *ChannelNotifier) defaultHTTPClient() *http.Client {
	return newSSRFProtectedClient(func() bool { return n.AllowPrivate }, 10*time.Second)
}

func newSSRFProtectedClient(allowPrivateFn func() bool, timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: timeout}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			allowPrivate := allowPrivateFn != nil && allowPrivateFn()
			if !allowPrivate {
				if ip := net.ParseIP(host); ip != nil {
					if isPrivateOrReservedIP(ip) {
						return nil, fmt.Errorf("%w: target IP is private or reserved", errSSRFBlocked)
					}
				} else {
					ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
					if err != nil {
						return nil, fmt.Errorf("resolve host: %w", err)
					}
					for _, ipAddr := range ips {
						if isPrivateOrReservedIP(ipAddr.IP) {
							return nil, fmt.Errorf("%w: resolved IP is private or reserved", errSSRFBlocked)
						}
					}
					if len(ips) > 0 {
						addr = net.JoinHostPort(ips[0].IP.String(), port)
					}
				}
			}
			return dialer.DialContext(ctx, network, addr)
		},
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			allowPrivate := allowPrivateFn != nil && allowPrivateFn()
			return ValidateWebhookURL(req.Context(), req.URL.String(), allowPrivate)
		},
	}
}

// Validate checks that provider is supported and cfg passes provider validation.
func (n *ChannelNotifier) Validate(provider string, cfg map[string]string) error {
	p, ok := n.provider(provider)
	if !ok {
		return fmt.Errorf("不支持的通知渠道类型: %s", strings.TrimSpace(provider))
	}
	return p.ValidateConfig(cfg, n.AllowPrivate)
}

// Notify fans out matching events concurrently to active notification channels with bounded timeout.
func (n *ChannelNotifier) Notify(ctx context.Context, ev events.Event) error {
	if n.Store == nil {
		return nil
	}
	channels, err := n.Store.ListNotificationChannels(ctx)
	if err != nil {
		return err
	}
	var matching []store.NotificationChannel
	for _, ch := range channels {
		if !ch.IsActive || !webhookMatchesEvent(ch.Events, ev.Type) {
			continue
		}
		matching = append(matching, ch)
	}
	if len(matching) == 0 {
		return nil
	}
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	for _, ch := range matching {
		wg.Add(1)
		go func(channel store.NotificationChannel) {
			defer wg.Done()
			sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			if err := n.deliverChannel(sendCtx, &channel, ev); err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
			}
		}(ch)
	}
	wg.Wait()
	return firstErr
}

// SendTest sends a synthetic test event to the specified notification channel and records its delivery status.
func (n *ChannelNotifier) SendTest(ctx context.Context, ch *store.NotificationChannel) error {
	if ch == nil {
		return errors.New("notification channel is nil")
	}
	ev := events.Event{
		Type:       "channel.test",
		TargetType: "notification_channel",
		TargetID:   ch.ID,
		Title:      "TeamBoard 通知渠道测试",
		Body:       fmt.Sprintf("渠道「%s」(%s) 测试通知", ch.Name, ch.Provider),
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
	}
	sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return n.deliverChannel(sendCtx, ch, ev)
}

func (n *ChannelNotifier) deliverChannel(ctx context.Context, ch *store.NotificationChannel, ev events.Event) error {
	now := time.Now().UTC().Format(time.RFC3339)
	p, ok := n.provider(ch.Provider)
	if !ok {
		err := fmt.Errorf("不支持的通知渠道类型: %s", ch.Provider)
		n.recordDelivery(ctx, ch.ID, "error", err.Error(), now)
		return err
	}
	if err := p.ValidateConfig(ch.Config, n.AllowPrivate); err != nil {
		status := "error"
		if errors.Is(err, errSSRFBlocked) || strings.Contains(err.Error(), "内网") || strings.Contains(err.Error(), "本地") || strings.Contains(err.Error(), "SSRF") {
			status = "blocked"
		}
		n.recordDelivery(ctx, ch.ID, status, err.Error(), now)
		return err
	}
	if err := p.Send(ctx, ch.Config, ev); err != nil {
		status := "error"
		if errors.Is(err, errSSRFBlocked) || strings.Contains(err.Error(), "SSRF") {
			status = "blocked"
		}
		n.recordDelivery(ctx, ch.ID, status, err.Error(), now)
		return err
	}
	n.recordDelivery(ctx, ch.ID, "success", "", now)
	return nil
}

func (n *ChannelNotifier) recordDelivery(ctx context.Context, id int64, status, errMsg, triggeredAt string) {
	if n.Store == nil || id <= 0 {
		return
	}
	_ = n.Store.UpdateNotificationChannelDelivery(ctx, id, status, errMsg, triggeredAt)
}

func normalizeProvider(p string) string {
	return strings.ToLower(strings.TrimSpace(p))
}

func containsCRLF(s string) bool {
	return strings.ContainsAny(s, "\r\n\x00")
}

func sanitizeHeaderText(s string) string {
	replacer := strings.NewReplacer("\r", " ", "\n", " ", "\x00", "")
	return strings.TrimSpace(replacer.Replace(s))
}

func formatEventTitle(ev events.Event) string {
	title := strings.TrimSpace(ev.Title)
	if title != "" {
		return title
	}
	if ev.Type != "" {
		return "TeamBoard 事件: " + ev.Type
	}
	return "TeamBoard 通知"
}

func formatEventText(ev events.Event) string {
	var b strings.Builder
	b.WriteString(formatEventTitle(ev))
	if body := strings.TrimSpace(ev.Body); body != "" {
		b.WriteString("\n")
		b.WriteString(body)
	}
	if actor := strings.TrimSpace(ev.ActorName); actor != "" {
		b.WriteString("\n操作人: ")
		b.WriteString(actor)
	}
	if ev.Type != "" {
		b.WriteString("\n事件类型: ")
		b.WriteString(ev.Type)
	}
	if link := strings.TrimSpace(ev.Link); link != "" {
		b.WriteString("\n链接: ")
		b.WriteString(link)
	}
	if ts := strings.TrimSpace(ev.Timestamp); ts != "" {
		b.WriteString("\n时间: ")
		b.WriteString(ts)
	}
	return b.String()
}

func formatEventMarkdown(ev events.Event) string {
	var b strings.Builder
	b.WriteString("### ")
	b.WriteString(formatEventTitle(ev))
	if body := strings.TrimSpace(ev.Body); body != "" {
		b.WriteString("\n\n")
		b.WriteString(body)
	}
	if actor := strings.TrimSpace(ev.ActorName); actor != "" {
		b.WriteString("\n\n- **操作人**: ")
		b.WriteString(actor)
	}
	if ev.Type != "" {
		b.WriteString("\n- **事件类型**: ")
		b.WriteString(ev.Type)
	}
	if link := strings.TrimSpace(ev.Link); link != "" {
		b.WriteString("\n- **链接**: ")
		b.WriteString(link)
	}
	if ts := strings.TrimSpace(ev.Timestamp); ts != "" {
		b.WriteString("\n- **时间**: ")
		b.WriteString(ts)
	}
	return b.String()
}

func validateExternalURL(rawURL string, allowPrivate bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := ValidateWebhookURL(ctx, rawURL, allowPrivate); err != nil {
		if strings.Contains(err.Error(), "内网") || strings.Contains(err.Error(), "本地") {
			return fmt.Errorf("%w: %s", errSSRFBlocked, err.Error())
		}
		return err
	}
	return nil
}

func postJSONRequest(ctx context.Context, client *http.Client, targetURL string, headers map[string]string, payload any) ([]byte, int, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return respBody, resp.StatusCode, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return respBody, resp.StatusCode, nil
}

// --- 1. SMTP Provider ---

type smtpProvider struct{}

func (p *smtpProvider) Type() string { return "smtp" }

func parseSMTPConfig(cfg map[string]string) (host, port, username, password, from string, recipients []string, tlsMode string, err error) {
	rawHost := cfg["host"]
	if containsCRLF(rawHost) {
		return "", "", "", "", "", nil, "", errors.New("SMTP host 包含非法字符")
	}
	host = strings.TrimSpace(rawHost)
	if host == "" {
		return "", "", "", "", "", nil, "", errors.New("SMTP host 不能为空")
	}
	if strings.ContainsAny(host, " \t") {
		return "", "", "", "", "", nil, "", errors.New("SMTP host 包含非法字符")
	}

	rawPort := cfg["port"]
	if containsCRLF(rawPort) {
		return "", "", "", "", "", nil, "", errors.New("SMTP port 包含非法字符")
	}
	port = strings.TrimSpace(rawPort)
	if port == "" {
		port = "587"
	}
	portNum, convErr := strconv.Atoi(port)
	if convErr != nil || portNum < 1 || portNum > 65535 {
		return "", "", "", "", "", nil, "", errors.New("SMTP port 需为 1-65535 的整数")
	}

	rawUser := cfg["username"]
	if containsCRLF(rawUser) {
		return "", "", "", "", "", nil, "", errors.New("SMTP username 包含非法字符")
	}
	username = strings.TrimSpace(rawUser)
	password = cfg["password"]

	rawFrom := cfg["from"]
	if containsCRLF(rawFrom) {
		return "", "", "", "", "", nil, "", errors.New("SMTP from 包含非法换行符")
	}
	from = strings.TrimSpace(rawFrom)
	if from == "" {
		return "", "", "", "", "", nil, "", errors.New("SMTP from 发件人不能为空")
	}
	fromAddr, mailErr := mail.ParseAddress(from)
	if mailErr != nil || containsCRLF(fromAddr.Address) {
		return "", "", "", "", "", nil, "", errors.New("SMTP from 邮箱格式无效")
	}
	from = fromAddr.Address

	rawTo := cfg["to"]
	if containsCRLF(rawTo) {
		return "", "", "", "", "", nil, "", errors.New("SMTP to 包含非法换行符")
	}
	for _, part := range strings.Split(rawTo, ",") {
		addrStr := strings.TrimSpace(part)
		if addrStr == "" {
			continue
		}
		parsed, parseErr := mail.ParseAddress(addrStr)
		if parseErr != nil || containsCRLF(parsed.Address) {
			return "", "", "", "", "", nil, "", fmt.Errorf("SMTP to 收件人邮箱格式无效: %s", addrStr)
		}
		recipients = append(recipients, parsed.Address)
	}
	if len(recipients) == 0 {
		return "", "", "", "", "", nil, "", errors.New("SMTP to 收件人不能为空")
	}

	rawTLS := cfg["tls_mode"]
	if containsCRLF(rawTLS) {
		return "", "", "", "", "", nil, "", errors.New("SMTP tls_mode 包含非法字符")
	}
	tlsMode = strings.ToLower(strings.TrimSpace(rawTLS))
	if tlsMode == "" {
		tlsMode = "starttls"
	}
	switch tlsMode {
	case "starttls", "ssl", "none":
	default:
		return "", "", "", "", "", nil, "", errors.New("SMTP tls_mode 仅支持 starttls、ssl 或 none")
	}
	return host, port, username, password, from, recipients, tlsMode, nil
}

func (p *smtpProvider) ValidateConfig(cfg map[string]string, _ bool) error {
	_, _, _, _, _, _, _, err := parseSMTPConfig(cfg)
	return err
}

func buildSMTPMessage(from string, recipients []string, subject, body string) ([]byte, error) {
	if containsCRLF(from) {
		return nil, errors.New("SMTP from header contains CRLF")
	}
	for _, r := range recipients {
		if containsCRLF(r) {
			return nil, errors.New("SMTP to header contains CRLF")
		}
	}
	if containsCRLF(subject) {
		return nil, errors.New("SMTP subject contains CRLF")
	}
	encodedSubject := mime.QEncoding.Encode("utf-8", subject)
	var msg bytes.Buffer
	msg.WriteString("From: " + from + "\r\n")
	msg.WriteString("To: " + strings.Join(recipients, ", ") + "\r\n")
	msg.WriteString("Subject: " + encodedSubject + "\r\n")
	msg.WriteString("Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\n")
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n"))
	return msg.Bytes(), nil
}

func (p *smtpProvider) Send(ctx context.Context, cfg map[string]string, ev events.Event) error {
	host, port, username, password, from, recipients, tlsMode, err := parseSMTPConfig(cfg)
	if err != nil {
		return err
	}

	subject := sanitizeHeaderText(formatEventTitle(ev))
	msgBytes, err := buildSMTPMessage(from, recipients, subject, formatEventText(ev))
	if err != nil {
		return err
	}

	addr := net.JoinHostPort(host, port)
	timeout := 10 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		if rem := time.Until(deadline); rem > 0 && rem < timeout {
			timeout = rem
		}
	}

	var conn net.Conn
	if tlsMode == "ssl" {
		dialer := &net.Dialer{Timeout: timeout}
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{
			ServerName: host,
			MinVersion: tls.VersionTLS12,
		})
	} else {
		conn, err = net.DialTimeout("tcp", addr, timeout)
	}
	if err != nil {
		return fmt.Errorf("SMTP 连接失败: %w", err)
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("SMTP 客户端初始化失败: %w", err)
	}
	defer func() { _ = client.Close() }()

	if tlsMode == "starttls" {
		if err := client.StartTLS(&tls.Config{
			ServerName: host,
			MinVersion: tls.VersionTLS12,
		}); err != nil {
			return fmt.Errorf("SMTP STARTTLS 失败: %w", err)
		}
	}

	if username != "" || password != "" {
		if err := client.Auth(smtp.PlainAuth("", username, password, host)); err != nil {
			return fmt.Errorf("SMTP 认证失败: %w", err)
		}
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("SMTP MAIL FROM 失败: %w", err)
	}
	for _, rcpt := range recipients {
		if err := client.Rcpt(rcpt); err != nil {
			return fmt.Errorf("SMTP RCPT TO 失败: %w", err)
		}
	}
	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA 失败: %w", err)
	}
	if _, err := wc.Write(msgBytes); err != nil {
		_ = wc.Close()
		return fmt.Errorf("SMTP 写入邮件失败: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("SMTP 提交邮件失败: %w", err)
	}
	return client.Quit()
}

// --- 2. QQ OneBot Provider ---

type qqOneBotProvider struct {
	clientFn       func() *http.Client
	allowPrivateFn func() bool
}

func (p *qqOneBotProvider) Type() string { return "qq_onebot" }

func (p *qqOneBotProvider) ValidateConfig(cfg map[string]string, allowPrivate bool) error {
	apiURL := strings.TrimSpace(cfg["api_url"])
	if apiURL == "" {
		return errors.New("OneBot api_url 不能为空")
	}
	if err := validateExternalURL(apiURL, allowPrivate); err != nil {
		return err
	}
	targetType := strings.ToLower(strings.TrimSpace(cfg["target_type"]))
	if targetType != "group" && targetType != "private" {
		return errors.New("OneBot target_type 仅支持 group 或 private")
	}
	targetID := strings.TrimSpace(cfg["target_id"])
	id, err := strconv.ParseInt(targetID, 10, 64)
	if err != nil || id <= 0 {
		return errors.New("OneBot target_id 需为正整数")
	}
	return nil
}

func (p *qqOneBotProvider) Send(ctx context.Context, cfg map[string]string, ev events.Event) error {
	allowPrivate := p.allowPrivateFn != nil && p.allowPrivateFn()
	if err := p.ValidateConfig(cfg, allowPrivate); err != nil {
		return err
	}
	apiURL := strings.TrimRight(strings.TrimSpace(cfg["api_url"]), "/")
	targetType := strings.ToLower(strings.TrimSpace(cfg["target_type"]))
	targetID, _ := strconv.ParseInt(strings.TrimSpace(cfg["target_id"]), 10, 64)

	endpoint := apiURL + "/send_group_msg"
	payload := map[string]any{
		"message": formatEventText(ev),
	}
	if targetType == "group" {
		payload["group_id"] = targetID
	} else {
		endpoint = apiURL + "/send_private_msg"
		payload["user_id"] = targetID
	}

	headers := map[string]string{}
	if token := strings.TrimSpace(cfg["access_token"]); token != "" {
		headers["Authorization"] = "Bearer " + token
	}

	client := p.client()
	_, _, err := postJSONRequest(ctx, client, endpoint, headers, payload)
	return err
}

func (p *qqOneBotProvider) client() *http.Client {
	if p.clientFn != nil {
		return p.clientFn()
	}
	return newSSRFProtectedClient(p.allowPrivateFn, 10*time.Second)
}

// --- 3. QQ Official Bot Provider ---

type qqOfficialProvider struct {
	clientFn func() *http.Client
	tokenURL string
	apiBase  string
}

func (p *qqOfficialProvider) Type() string { return "qq_official" }

func (p *qqOfficialProvider) ValidateConfig(cfg map[string]string, _ bool) error {
	if strings.TrimSpace(cfg["app_id"]) == "" {
		return errors.New("QQ 官方机器人 app_id 不能为空")
	}
	if strings.TrimSpace(cfg["app_secret"]) == "" {
		return errors.New("QQ 官方机器人 app_secret 不能为空")
	}
	targetType := strings.ToLower(strings.TrimSpace(cfg["target_type"]))
	if targetType != "group" && targetType != "channel" {
		return errors.New("QQ 官方机器人 target_type 仅支持 group 或 channel")
	}
	openID := strings.TrimSpace(cfg["target_openid"])
	if openID == "" || strings.ContainsAny(openID, "/?# \t\r\n") {
		return errors.New("QQ 官方机器人 target_openid 格式无效")
	}
	return nil
}

func (p *qqOfficialProvider) Send(ctx context.Context, cfg map[string]string, ev events.Event) error {
	if err := p.ValidateConfig(cfg, true); err != nil {
		return err
	}
	tokenURL := p.tokenURL
	if tokenURL == "" {
		tokenURL = qqOfficialTokenURL
	}
	apiBase := p.apiBase
	if apiBase == "" {
		apiBase = qqOfficialAPIBase
	}

	client := p.client()
	tokenBody, _, err := postJSONRequest(ctx, client, tokenURL, nil, map[string]string{
		"appId":        strings.TrimSpace(cfg["app_id"]),
		"clientSecret": strings.TrimSpace(cfg["app_secret"]),
	})
	if err != nil {
		return fmt.Errorf("QQ 官方获取 access_token 失败: %w", err)
	}
	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(tokenBody, &tokenResp); err != nil || strings.TrimSpace(tokenResp.AccessToken) == "" {
		return errors.New("QQ 官方返回无效 access_token")
	}

	targetType := strings.ToLower(strings.TrimSpace(cfg["target_type"]))
	openID := url.PathEscape(strings.TrimSpace(cfg["target_openid"]))
	endpoint := strings.TrimRight(apiBase, "/") + "/v2/groups/" + openID + "/messages"
	if targetType == "channel" {
		endpoint = strings.TrimRight(apiBase, "/") + "/channels/" + openID + "/messages"
	}

	_, _, err = postJSONRequest(ctx, client, endpoint, map[string]string{
		"Authorization": "QQBot " + tokenResp.AccessToken,
	}, map[string]any{
		"content":  formatEventText(ev),
		"msg_type": 0,
	})
	return err
}

func (p *qqOfficialProvider) client() *http.Client {
	if p.clientFn != nil {
		return p.clientFn()
	}
	return &http.Client{Timeout: 10 * time.Second}
}

// --- 4. Feishu Provider ---

type feishuProvider struct {
	clientFn       func() *http.Client
	allowPrivateFn func() bool
}

func (p *feishuProvider) Type() string { return "feishu" }

func (p *feishuProvider) ValidateConfig(cfg map[string]string, allowPrivate bool) error {
	webhookURL := strings.TrimSpace(cfg["webhook_url"])
	if webhookURL == "" {
		return errors.New("飞书 webhook_url 不能为空")
	}
	return validateExternalURL(webhookURL, allowPrivate)
}

func (p *feishuProvider) Send(ctx context.Context, cfg map[string]string, ev events.Event) error {
	allowPrivate := p.allowPrivateFn != nil && p.allowPrivateFn()
	if err := p.ValidateConfig(cfg, allowPrivate); err != nil {
		return err
	}
	webhookURL := strings.TrimSpace(cfg["webhook_url"])
	payload := map[string]any{
		"msg_type": "text",
		"content": map[string]string{
			"text": formatEventText(ev),
		},
	}
	if secret := strings.TrimSpace(cfg["secret"]); secret != "" {
		ts := strconv.FormatInt(time.Now().Unix(), 10)
		stringToSign := ts + "\n" + secret
		mac := hmac.New(sha256.New, []byte(stringToSign))
		payload["timestamp"] = ts
		payload["sign"] = base64.StdEncoding.EncodeToString(mac.Sum(nil))
	}
	_, _, err := postJSONRequest(ctx, p.client(), webhookURL, nil, payload)
	return err
}

func (p *feishuProvider) client() *http.Client {
	if p.clientFn != nil {
		return p.clientFn()
	}
	return newSSRFProtectedClient(p.allowPrivateFn, 10*time.Second)
}

// --- 5. DingTalk Provider ---

type dingtalkProvider struct {
	clientFn       func() *http.Client
	allowPrivateFn func() bool
}

func (p *dingtalkProvider) Type() string { return "dingtalk" }

func (p *dingtalkProvider) ValidateConfig(cfg map[string]string, allowPrivate bool) error {
	webhookURL := strings.TrimSpace(cfg["webhook_url"])
	if webhookURL == "" {
		return errors.New("钉钉 webhook_url 不能为空")
	}
	return validateExternalURL(webhookURL, allowPrivate)
}

func (p *dingtalkProvider) Send(ctx context.Context, cfg map[string]string, ev events.Event) error {
	allowPrivate := p.allowPrivateFn != nil && p.allowPrivateFn()
	if err := p.ValidateConfig(cfg, allowPrivate); err != nil {
		return err
	}
	targetURL := strings.TrimSpace(cfg["webhook_url"])
	if secret := strings.TrimSpace(cfg["secret"]); secret != "" {
		u, err := url.Parse(targetURL)
		if err != nil {
			return err
		}
		tsMs := strconv.FormatInt(time.Now().UnixMilli(), 10)
		stringToSign := tsMs + "\n" + secret
		mac := hmac.New(sha256.New, []byte(secret))
		_, _ = mac.Write([]byte(stringToSign))
		sign := base64.StdEncoding.EncodeToString(mac.Sum(nil))

		q := u.Query()
		q.Set("timestamp", tsMs)
		q.Set("sign", sign)
		u.RawQuery = q.Encode()
		targetURL = u.String()
	}

	payload := map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": formatEventTitle(ev),
			"text":  formatEventMarkdown(ev),
		},
	}
	_, _, err := postJSONRequest(ctx, p.client(), targetURL, nil, payload)
	return err
}

func (p *dingtalkProvider) client() *http.Client {
	if p.clientFn != nil {
		return p.clientFn()
	}
	return newSSRFProtectedClient(p.allowPrivateFn, 10*time.Second)
}

// --- 6. WeCom Provider ---

type wecomProvider struct {
	clientFn       func() *http.Client
	allowPrivateFn func() bool
}

func (p *wecomProvider) Type() string { return "wecom" }

func (p *wecomProvider) ValidateConfig(cfg map[string]string, allowPrivate bool) error {
	webhookURL := strings.TrimSpace(cfg["webhook_url"])
	if webhookURL == "" {
		return errors.New("企业微信 webhook_url 不能为空")
	}
	return validateExternalURL(webhookURL, allowPrivate)
}

func (p *wecomProvider) Send(ctx context.Context, cfg map[string]string, ev events.Event) error {
	allowPrivate := p.allowPrivateFn != nil && p.allowPrivateFn()
	if err := p.ValidateConfig(cfg, allowPrivate); err != nil {
		return err
	}
	webhookURL := strings.TrimSpace(cfg["webhook_url"])
	payload := map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": formatEventMarkdown(ev),
		},
	}
	_, _, err := postJSONRequest(ctx, p.client(), webhookURL, nil, payload)
	return err
}

func (p *wecomProvider) client() *http.Client {
	if p.clientFn != nil {
		return p.clientFn()
	}
	return newSSRFProtectedClient(p.allowPrivateFn, 10*time.Second)
}
