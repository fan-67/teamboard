package ops

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
)

type LogEntry struct {
	Time  string         `json:"time"`
	Level string         `json:"level"`
	Msg   string         `json:"msg"`
	Attrs map[string]any `json:"attrs,omitempty"`
}

// LogBuffer stores recent sanitized log entries in a bounded thread-safe circular buffer.
type LogBuffer struct {
	mu      sync.RWMutex
	entries []LogEntry
	cap     int
	next    int
	count   int
}

func NewLogBuffer(capacity int) *LogBuffer {
	if capacity < 1 {
		capacity = 200
	}
	return &LogBuffer{
		entries: make([]LogEntry, capacity),
		cap:     capacity,
	}
}

func (b *LogBuffer) Add(e LogEntry) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries[b.next] = e
	b.next = (b.next + 1) % b.cap
	if b.count < b.cap {
		b.count++
	}
}

// Entries returns up to limit entries in newest-first order.
func (b *LogBuffer) Entries(limit int) []LogEntry {
	if b == nil {
		return []LogEntry{}
	}
	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.count == 0 {
		return []LogEntry{}
	}
	n := b.count
	if limit > 0 && limit < n {
		n = limit
	}
	out := make([]LogEntry, 0, n)
	for i := 0; i < n; i++ {
		idx := (b.next - 1 - i + b.cap) % b.cap
		out = append(out, b.entries[idx])
	}
	return out
}

var sensitiveKeyFragments = []string{
	"password",
	"secret",
	"token",
	"auth",
	"dsn",
	"database_url",
	"cookie",
	"key",
}

func isSensitiveKey(k string) bool {
	lk := strings.ToLower(strings.TrimSpace(k))
	for _, frag := range sensitiveKeyFragments {
		if strings.Contains(lk, frag) {
			return true
		}
	}
	return false
}

func sanitizeValue(key string, val any) any {
	if isSensitiveKey(key) {
		return "***"
	}
	switch v := val.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for mk, mv := range v {
			out[mk] = sanitizeValue(mk, mv)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = sanitizeValue("", item)
		}
		return out
	case error:
		return v.Error()
	default:
		return v
	}
}

func slogValueToAny(key string, v slog.Value) any {
	v = v.Resolve()
	if isSensitiveKey(key) {
		return "***"
	}
	switch v.Kind() {
	case slog.KindGroup:
		attrs := v.Group()
		m := make(map[string]any, len(attrs))
		for _, a := range attrs {
			if a.Key == "" {
				continue
			}
			m[a.Key] = slogValueToAny(a.Key, a.Value)
		}
		return m
	case slog.KindTime:
		return v.Time().UTC().Format(time.RFC3339)
	case slog.KindDuration:
		return v.Duration().String()
	case slog.KindAny:
		return sanitizeValue(key, v.Any())
	case slog.KindBool:
		return v.Bool()
	case slog.KindInt64:
		return v.Int64()
	case slog.KindUint64:
		return v.Uint64()
	case slog.KindFloat64:
		return v.Float64()
	case slog.KindString:
		return v.String()
	default:
		return fmt.Sprint(v.Any())
	}
}

func shouldCaptureRecord(r slog.Record) bool {
	if r.Level >= slog.LevelWarn {
		return true
	}
	if r.Level >= slog.LevelInfo {
		msg := strings.ToLower(r.Message)
		return strings.Contains(msg, "backup") ||
			strings.Contains(msg, "server listening") ||
			strings.Contains(msg, "upgrade")
	}
	return false
}

type teeHandler struct {
	primary  slog.Handler
	buf      *LogBuffer
	preAttrs []slog.Attr
	groups   []string
}

// NewTeeHandler forwards all logs to primary and captures sanitized operational records into buf.
func NewTeeHandler(primary slog.Handler, buf *LogBuffer) slog.Handler {
	return &teeHandler{
		primary: primary,
		buf:     buf,
	}
}

func (h *teeHandler) Enabled(ctx context.Context, level slog.Level) bool {
	if h.primary != nil {
		return h.primary.Enabled(ctx, level)
	}
	return true
}

func (h *teeHandler) Handle(ctx context.Context, r slog.Record) error {
	var primaryErr error
	if h.primary != nil {
		primaryErr = h.primary.Handle(ctx, r)
	}
	if h.buf != nil && shouldCaptureRecord(r) {
		attrs := make(map[string]any)
		putAttr := func(a slog.Attr) {
			if a.Equal(slog.Attr{}) {
				return
			}
			key := a.Key
			if len(h.groups) > 0 && key != "" {
				key = strings.Join(append(append([]string(nil), h.groups...), key), ".")
			}
			if key == "" {
				if a.Value.Kind() == slog.KindGroup {
					for _, ga := range a.Value.Group() {
						if ga.Key != "" {
							gKey := ga.Key
							if len(h.groups) > 0 {
								gKey = strings.Join(append(append([]string(nil), h.groups...), gKey), ".")
							}
							attrs[gKey] = slogValueToAny(ga.Key, ga.Value)
						}
					}
				}
				return
			}
			attrs[key] = slogValueToAny(a.Key, a.Value)
		}

		for _, a := range h.preAttrs {
			putAttr(a)
		}
		r.Attrs(func(a slog.Attr) bool {
			putAttr(a)
			return true
		})

		ts := r.Time
		if ts.IsZero() {
			ts = time.Now()
		}
		entry := LogEntry{
			Time:  ts.UTC().Format(time.RFC3339),
			Level: r.Level.String(),
			Msg:   r.Message,
		}
		if len(attrs) > 0 {
			entry.Attrs = attrs
		}
		h.buf.Add(entry)
	}
	return primaryErr
}

func (h *teeHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	var nextPrimary slog.Handler
	if h.primary != nil {
		nextPrimary = h.primary.WithAttrs(attrs)
	}
	combined := make([]slog.Attr, 0, len(h.preAttrs)+len(attrs))
	combined = append(combined, h.preAttrs...)
	combined = append(combined, attrs...)
	return &teeHandler{
		primary:  nextPrimary,
		buf:      h.buf,
		preAttrs: combined,
		groups:   h.groups,
	}
}

func (h *teeHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	var nextPrimary slog.Handler
	if h.primary != nil {
		nextPrimary = h.primary.WithGroup(name)
	}
	nextGroups := make([]string, len(h.groups)+1)
	copy(nextGroups, h.groups)
	nextGroups[len(h.groups)] = name
	return &teeHandler{
		primary:  nextPrimary,
		buf:      h.buf,
		preAttrs: h.preAttrs,
		groups:   nextGroups,
	}
}
