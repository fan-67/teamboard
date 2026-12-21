package notify

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"teamboard/internal/events"
	"teamboard/internal/store"
)

func TestChannelValidationCRLFAndSSRF(t *testing.T) {
	cn := NewChannelNotifier(nil, false, nil)

	// Unknown provider
	if err := cn.Validate("unknown_provider", map[string]string{}); err == nil {
		t.Fatalf("expected error for unknown provider")
	}

	// SMTP CRLF injection in from/to/host/username
	crlfCases := []struct {
		name string
		cfg  map[string]string
	}{
		{
			name: "crlf in from",
			cfg: map[string]string{
				"host": "smtp.example.com",
				"from": "bot@example.com\r\nBcc: evil@example.com",
				"to":   "team@example.com",
			},
		},
		{
			name: "lf in to",
			cfg: map[string]string{
				"host": "smtp.example.com",
				"from": "bot@example.com",
				"to":   "team@example.com\nCc: evil@example.com",
			},
		},
		{
			name: "crlf in host",
			cfg: map[string]string{
				"host": "smtp.example.com\r\n",
				"from": "bot@example.com",
				"to":   "team@example.com",
			},
		},
		{
			name: "crlf in username",
			cfg: map[string]string{
				"host":     "smtp.example.com",
				"username": "user\r\n",
				"from":     "bot@example.com",
				"to":       "team@example.com",
			},
		},
		{
			name: "invalid tls_mode",
			cfg: map[string]string{
				"host":     "smtp.example.com",
				"from":     "bot@example.com",
				"to":       "team@example.com",
				"tls_mode": "invalid",
			},
		},
	}
	for _, tc := range crlfCases {
		if err := cn.Validate("smtp", tc.cfg); err == nil {
			t.Fatalf("%s: expected validation error, got nil", tc.name)
		}
	}

	// Valid SMTP config
	if err := cn.Validate("smtp", map[string]string{
		"host":     "smtp.example.com",
		"port":     "587",
		"from":     "bot@example.com",
		"to":       "a@example.com, b@example.com",
		"tls_mode": "starttls",
	}); err != nil {
		t.Fatalf("expected valid smtp config, got %v", err)
	}

	// buildSMTPMessage rejects CRLF in from/to/subject
	if _, err := buildSMTPMessage("a@b.com\r\n", []string{"c@d.com"}, "hi", "body"); err == nil {
		t.Fatalf("expected buildSMTPMessage error on from CRLF")
	}
	if _, err := buildSMTPMessage("a@b.com", []string{"c@d.com\n"}, "hi", "body"); err == nil {
		t.Fatalf("expected buildSMTPMessage error on to CRLF")
	}
	if _, err := buildSMTPMessage("a@b.com", []string{"c@d.com"}, "hi\r\nBcc: x@y.com", "body"); err == nil {
		t.Fatalf("expected buildSMTPMessage error on subject CRLF")
	}

	// SSRF block across qq_onebot, feishu, dingtalk, wecom
	ssrfTargets := []string{
		"http://127.0.0.1:8080/hook",
		"http://localhost:5700",
		"http://10.0.0.5/webhook",
		"http://169.254.169.254/latest/meta-data/",
	}
	for _, target := range ssrfTargets {
		if err := cn.Validate("qq_onebot", map[string]string{
			"api_url": target, "target_type": "group", "target_id": "12345",
		}); err == nil {
			t.Fatalf("qq_onebot: expected SSRF block for %s", target)
		}
		for _, prov := range []string{"feishu", "dingtalk", "wecom"} {
			if err := cn.Validate(prov, map[string]string{"webhook_url": target}); err == nil {
				t.Fatalf("%s: expected SSRF block for %s", prov, target)
			}
		}
	}

	// qq_onebot validation checks
	if err := cn.Validate("qq_onebot", map[string]string{
		"api_url": "https://bot.example.com", "target_type": "invalid", "target_id": "12345",
	}); err == nil {
		t.Fatalf("expected qq_onebot invalid target_type error")
	}
	if err := cn.Validate("qq_onebot", map[string]string{
		"api_url": "https://bot.example.com", "target_type": "group", "target_id": "not-a-number",
	}); err == nil {
		t.Fatalf("expected qq_onebot non-numeric target_id error")
	}
}

func TestChannelProvidersHTTPDelivery(t *testing.T) {
	cn := NewChannelNotifier(nil, true, nil)
	ev := events.Event{
		Type:      "task.created",
		ActorName: "Alice",
		Title:     "完成 M3A 开发",
		Body:      "需要验证全渠道推送",
		Link:      "/tasks/42",
		Timestamp: "2026-12-21T07:00:00Z",
	}

	t.Run("qq_onebot", func(t *testing.T) {
		var gotPath, gotAuth string
		var gotBody map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			gotAuth = r.Header.Get("Authorization")
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		p, _ := cn.provider("qq_onebot")
		if err := p.Send(context.Background(), map[string]string{
			"api_url":      srv.URL,
			"access_token": "onebot-tok",
			"target_type":  "group",
			"target_id":    "987654",
		}, ev); err != nil {
			t.Fatalf("qq_onebot group send failed: %v", err)
		}
		if gotPath != "/send_group_msg" || gotAuth != "Bearer onebot-tok" || int64(gotBody["group_id"].(float64)) != 987654 {
			t.Fatalf("unexpected qq_onebot group request: path=%q auth=%q body=%+v", gotPath, gotAuth, gotBody)
		}

		if err := p.Send(context.Background(), map[string]string{
			"api_url":     srv.URL,
			"target_type": "private",
			"target_id":   "112233",
		}, ev); err != nil {
			t.Fatalf("qq_onebot private send failed: %v", err)
		}
		if gotPath != "/send_private_msg" || int64(gotBody["user_id"].(float64)) != 112233 {
			t.Fatalf("unexpected qq_onebot private request: path=%q body=%+v", gotPath, gotBody)
		}
	})

	t.Run("qq_official", func(t *testing.T) {
		var gotMsgPath, gotAuth string
		var gotMsgBody map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/app/getAppAccessToken" {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"access_token":"qq-access-xyz","expires_in":7200}`))
				return
			}
			gotMsgPath = r.URL.Path
			gotAuth = r.Header.Get("Authorization")
			_ = json.NewDecoder(r.Body).Decode(&gotMsgBody)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		p := &qqOfficialProvider{
			clientFn: func() *http.Client { return srv.Client() },
			tokenURL: srv.URL + "/app/getAppAccessToken",
			apiBase:  srv.URL,
		}
		if err := p.Send(context.Background(), map[string]string{
			"app_id":        "10001",
			"app_secret":    "sec-123",
			"target_type":   "group",
			"target_openid": "GROUP_OPENID_1",
		}, ev); err != nil {
			t.Fatalf("qq_official send failed: %v", err)
		}
		if gotMsgPath != "/v2/groups/GROUP_OPENID_1/messages" || gotAuth != "QQBot qq-access-xyz" {
			t.Fatalf("unexpected qq_official request: path=%q auth=%q body=%+v", gotMsgPath, gotAuth, gotMsgBody)
		}
	})

	t.Run("feishu", func(t *testing.T) {
		var gotBody map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		const secret = "feishu-signing-secret"
		p, _ := cn.provider("feishu")
		if err := p.Send(context.Background(), map[string]string{
			"webhook_url": srv.URL,
			"secret":      secret,
		}, ev); err != nil {
			t.Fatalf("feishu send failed: %v", err)
		}
		ts, _ := gotBody["timestamp"].(string)
		gotSign, _ := gotBody["sign"].(string)
		mac := hmac.New(sha256.New, []byte(ts+"\n"+secret))
		wantSign := base64.StdEncoding.EncodeToString(mac.Sum(nil))
		if ts == "" || gotSign != wantSign || gotBody["msg_type"] != "text" {
			t.Fatalf("unexpected feishu payload: got=%+v wantSign=%q", gotBody, wantSign)
		}
	})

	t.Run("dingtalk", func(t *testing.T) {
		var gotQueryTS, gotQuerySign string
		var gotBody map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotQueryTS = r.URL.Query().Get("timestamp")
			gotQuerySign = r.URL.Query().Get("sign")
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		const secret = "dingtalk-signing-secret"
		p, _ := cn.provider("dingtalk")
		if err := p.Send(context.Background(), map[string]string{
			"webhook_url": srv.URL + "/robot/send?access_token=abc",
			"secret":      secret,
		}, ev); err != nil {
			t.Fatalf("dingtalk send failed: %v", err)
		}
		mac := hmac.New(sha256.New, []byte(secret))
		_, _ = mac.Write([]byte(gotQueryTS + "\n" + secret))
		wantSign := base64.StdEncoding.EncodeToString(mac.Sum(nil))
		if gotQueryTS == "" || gotQuerySign != wantSign || gotBody["msgtype"] != "markdown" {
			t.Fatalf("unexpected dingtalk request: ts=%q sign=%q want=%q body=%+v", gotQueryTS, gotQuerySign, wantSign, gotBody)
		}
	})

	t.Run("wecom", func(t *testing.T) {
		var gotBody map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		p, _ := cn.provider("wecom")
		if err := p.Send(context.Background(), map[string]string{
			"webhook_url": srv.URL,
		}, ev); err != nil {
			t.Fatalf("wecom send failed: %v", err)
		}
		md, _ := gotBody["markdown"].(map[string]any)
		content, _ := md["content"].(string)
		if gotBody["msgtype"] != "markdown" || !strings.Contains(content, "完成 M3A 开发") {
			t.Fatalf("unexpected wecom payload: %+v", gotBody)
		}
	})
}

func TestChannelNotifierFanOut(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, store.Config{
		Driver:          "sqlite",
		SQLitePath:      filepath.Join(t.TempDir(), "notify.db"),
		SQLiteReadConns: 4,
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = st.Close() }()

	var (
		mu       sync.Mutex
		received = map[string]int{}
	)
	mkServer := func(label string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			received[label]++
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		}))
	}
	srvFeishu := mkServer("feishu")
	defer srvFeishu.Close()
	srvWeCom := mkServer("wecom")
	defer srvWeCom.Close()
	srvInactive := mkServer("inactive")
	defer srvInactive.Close()
	srvOtherEv := mkServer("other_event")
	defer srvOtherEv.Close()

	ch1, err := st.CreateNotificationChannel(ctx, &store.NotificationChannel{
		Name: "飞书", Provider: "feishu", Config: map[string]string{"webhook_url": srvFeishu.URL},
		Events: []string{"*"}, IsActive: true,
	})
	if err != nil {
		t.Fatalf("create ch1: %v", err)
	}
	ch2, err := st.CreateNotificationChannel(ctx, &store.NotificationChannel{
		Name: "企微", Provider: "wecom", Config: map[string]string{"webhook_url": srvWeCom.URL},
		Events: []string{"task.created"}, IsActive: true,
	})
	if err != nil {
		t.Fatalf("create ch2: %v", err)
	}
	chInactive, err := st.CreateNotificationChannel(ctx, &store.NotificationChannel{
		Name: "停用", Provider: "wecom", Config: map[string]string{"webhook_url": srvInactive.URL},
		Events: []string{"*"}, IsActive: false,
	})
	if err != nil {
		t.Fatalf("create chInactive: %v", err)
	}
	chOther, err := st.CreateNotificationChannel(ctx, &store.NotificationChannel{
		Name: "其他事件", Provider: "wecom", Config: map[string]string{"webhook_url": srvOtherEv.URL},
		Events: []string{"flow.approved"}, IsActive: true,
	})
	if err != nil {
		t.Fatalf("create chOther: %v", err)
	}

	cn := NewChannelNotifier(st, true, nil)
	if cn.Name() != "channels" {
		t.Fatalf("expected Name()='channels', got %q", cn.Name())
	}

	if err := cn.Notify(ctx, events.Event{
		Type:  "task.created",
		Title: "任务创建",
		Body:  "扇出测试",
	}); err != nil {
		t.Fatalf("Notify failed: %v", err)
	}

	mu.Lock()
	gotFeishu := received["feishu"]
	gotWeCom := received["wecom"]
	gotInactive := received["inactive"]
	gotOther := received["other_event"]
	mu.Unlock()

	if gotFeishu != 1 || gotWeCom != 1 || gotInactive != 0 || gotOther != 0 {
		t.Fatalf("unexpected fan-out counts: %+v", received)
	}

	got1, _ := st.GetNotificationChannel(ctx, ch1.ID)
	got2, _ := st.GetNotificationChannel(ctx, ch2.ID)
	got3, _ := st.GetNotificationChannel(ctx, chInactive.ID)
	got4, _ := st.GetNotificationChannel(ctx, chOther.ID)
	if got1.LastStatus != "success" || got1.LastTriggeredAt == "" || got2.LastStatus != "success" {
		t.Fatalf("expected delivery status recorded on active matching channels: ch1=%+v ch2=%+v", got1, got2)
	}
	if got3.LastStatus != "" || got4.LastStatus != "" {
		t.Fatalf("expected no delivery recorded for inactive/unmatched channels: ch3=%+v ch4=%+v", got3, got4)
	}
}
