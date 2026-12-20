package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"teamboard/internal/events"
	"teamboard/internal/store"
)

// Notifier is the pluggable notification channel seam (in-app, webhook, Feishu/DingTalk/WeCom/Email, etc.).
type Notifier interface {
	Name() string
	Notify(ctx context.Context, ev events.Event) error
}

// Dispatcher fans out events to all registered Notifiers.
type Dispatcher struct {
	mu        sync.RWMutex
	notifiers []Notifier
	logger    *slog.Logger
}

func NewDispatcher(logger *slog.Logger) *Dispatcher {
	if logger == nil {
		logger = slog.Default()
	}
	return &Dispatcher{logger: logger}
}

func (d *Dispatcher) Register(n Notifier) {
	if n == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.notifiers = append(d.notifiers, n)
}

func (d *Dispatcher) HandleEvent(ctx context.Context, ev events.Event) {
	d.mu.RLock()
	list := make([]Notifier, len(d.notifiers))
	copy(list, d.notifiers)
	d.mu.RUnlock()

	for _, n := range list {
		if err := n.Notify(ctx, ev); err != nil {
			d.logger.Warn("notifier delivery error", "notifier", n.Name(), "event", ev.Type, "err", err)
		}
	}
}

// InAppNotifier persists notifications to the notifications table for each recipient.
type InAppNotifier struct {
	Store store.NotifyStore
}

func NewInAppNotifier(st store.NotifyStore) *InAppNotifier {
	return &InAppNotifier{Store: st}
}

func (n *InAppNotifier) Name() string { return "in_app" }

func (n *InAppNotifier) Notify(ctx context.Context, ev events.Event) error {
	if n.Store == nil || len(ev.RecipientIDs) == 0 {
		return nil
	}
	notifySelf := false
	if ev.Payload != nil {
		if v, ok := ev.Payload["notify_self"].(bool); ok {
			notifySelf = v
		}
	}
	seen := make(map[int64]bool, len(ev.RecipientIDs))
	var firstErr error
	for _, uid := range ev.RecipientIDs {
		if uid <= 0 || seen[uid] {
			continue
		}
		if !notifySelf && uid == ev.ActorID {
			continue
		}
		seen[uid] = true
		if _, err := n.Store.CreateNotification(ctx, &store.Notification{
			UserID:    uid,
			EventType: ev.Type,
			Title:     ev.Title,
			Body:      ev.Body,
			Link:      ev.Link,
			CreatedAt: ev.Timestamp,
		}); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// WebhookNotifier delivers signed JSON payloads to configured HTTP webhooks with SSRF protection.
type WebhookNotifier struct {
	Store        store.NotifyStore
	Client       *http.Client
	AllowPrivate bool
}

func NewWebhookNotifier(st store.NotifyStore, allowPrivate bool, client *http.Client) *WebhookNotifier {
	wn := &WebhookNotifier{
		Store:        st,
		Client:       client,
		AllowPrivate: allowPrivate,
	}
	if wn.Client == nil {
		wn.Client = wn.defaultHTTPClient()
	}
	return wn
}

func (w *WebhookNotifier) Name() string { return "webhook" }

func (w *WebhookNotifier) defaultHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			if !w.AllowPrivate {
				if ip := net.ParseIP(host); ip != nil {
					if isPrivateOrReservedIP(ip) {
						return nil, errors.New("webhook target IP is blocked by SSRF policy")
					}
				} else {
					ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
					if err != nil {
						return nil, fmt.Errorf("resolve webhook host: %w", err)
					}
					for _, ipAddr := range ips {
						if isPrivateOrReservedIP(ipAddr.IP) {
							return nil, errors.New("webhook resolved IP is blocked by SSRF policy")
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
		Timeout:   5 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			return ValidateWebhookURL(req.Context(), req.URL.String(), w.AllowPrivate)
		},
	}
}

func (w *WebhookNotifier) Notify(ctx context.Context, ev events.Event) error {
	if w.Store == nil {
		return nil
	}
	hooks, err := w.Store.ListWebhooks(ctx)
	if err != nil {
		return err
	}
	var firstErr error
	for _, wh := range hooks {
		if !wh.IsActive || !webhookMatchesEvent(wh.Events, ev.Type) {
			continue
		}
		if _, _, err := w.SendWebhook(ctx, wh, ev); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// SendWebhook delivers a single event to the given webhook and records its delivery outcome.
func (w *WebhookNotifier) SendWebhook(ctx context.Context, wh store.Webhook, ev events.Event) (string, string, error) {
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := ValidateWebhookURL(ctx, wh.URL, w.AllowPrivate); err != nil {
		if w.Store != nil && wh.ID > 0 {
			_ = w.Store.UpdateWebhookDelivery(ctx, wh.ID, "blocked", err.Error(), now)
		}
		return "blocked", err.Error(), err
	}

	body, err := json.Marshal(ev)
	if err != nil {
		return "error", err.Error(), err
	}

	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, wh.URL, bytes.NewReader(body))
	if err != nil {
		if w.Store != nil && wh.ID > 0 {
			_ = w.Store.UpdateWebhookDelivery(ctx, wh.ID, "error", err.Error(), now)
		}
		return "error", err.Error(), err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-TeamBoard-Event", ev.Type)
	if wh.Secret != "" {
		mac := hmac.New(sha256.New, []byte(wh.Secret))
		_, _ = mac.Write(body)
		req.Header.Set("X-TeamBoard-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}

	client := w.Client
	if client == nil {
		client = w.defaultHTTPClient()
	}
	resp, err := client.Do(req)
	if err != nil {
		if w.Store != nil && wh.ID > 0 {
			_ = w.Store.UpdateWebhookDelivery(ctx, wh.ID, "error", err.Error(), now)
		}
		return "error", err.Error(), err
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()

	statusStr := fmt.Sprintf("%d", resp.StatusCode)
	errMsg := ""
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errMsg = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	if w.Store != nil && wh.ID > 0 {
		_ = w.Store.UpdateWebhookDelivery(ctx, wh.ID, statusStr, errMsg, now)
	}
	if errMsg != "" {
		return statusStr, errMsg, errors.New(errMsg)
	}
	return statusStr, "", nil
}

// SendToWebhook delivers a single event to the given webhook and returns any delivery error.
func (w *WebhookNotifier) SendToWebhook(ctx context.Context, wh store.Webhook, ev events.Event) error {
	_, _, err := w.SendWebhook(ctx, wh, ev)
	return err
}

func webhookMatchesEvent(subscribed []string, eventType string) bool {
	for _, ev := range subscribed {
		if ev == "*" || ev == eventType {
			return true
		}
	}
	return false
}

// ValidateWebhookURL checks URL scheme and rejects loopback/private/link-local targets unless allowPrivate is true.
func ValidateWebhookURL(ctx context.Context, rawURL string, allowPrivate bool) error {
	rawURL = strings.TrimSpace(rawURL)
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("无效的 Webhook URL")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("Webhook URL 仅支持 http 或 https 协议")
	}
	host := strings.TrimSpace(u.Hostname())
	if host == "" {
		return fmt.Errorf("Webhook URL 缺少主机名")
	}
	if allowPrivate {
		return nil
	}
	lowerHost := strings.ToLower(host)
	if lowerHost == "localhost" || strings.HasSuffix(lowerHost, ".localhost") {
		return fmt.Errorf("不允许使用本地或内网 Webhook 地址")
	}
	if ip := net.ParseIP(host); ip != nil {
		if isPrivateOrReservedIP(ip) {
			return fmt.Errorf("不允许使用内网或保留 IP 地址")
		}
		return nil
	}
	resolveCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(resolveCtx, host)
	if err != nil {
		return fmt.Errorf("无法解析 Webhook 主机名: %w", err)
	}
	for _, ipAddr := range ips {
		if isPrivateOrReservedIP(ipAddr.IP) {
			return fmt.Errorf("Webhook 域名解析到内网或保留 IP 地址")
		}
	}
	return nil
}

func isPrivateOrReservedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	// Check CGNAT 100.64.0.0/10
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
			return true
		}
	}
	return false
}
