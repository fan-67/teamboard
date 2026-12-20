package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Event represents a domain event published across SSE and notification channels.
type Event struct {
	Type         string         `json:"type"`
	ActorID      int64          `json:"actor_id"`
	ActorName    string         `json:"actor_name"`
	TargetType   string         `json:"target_type"`
	TargetID     int64          `json:"target_id"`
	ProjectID    int64          `json:"project_id,omitempty"`
	Title        string         `json:"title"`
	Body         string         `json:"body,omitempty"`
	Link         string         `json:"link,omitempty"`
	RecipientIDs []int64        `json:"recipient_ids,omitempty"`
	Payload      map[string]any `json:"payload,omitempty"`
	Timestamp    string         `json:"timestamp"`
}

// Subscriber processes a published Event asynchronously.
type Subscriber func(ctx context.Context, ev Event)

type namedSubscriber struct {
	name string
	fn   Subscriber
}

// Bus is a thread-safe, non-blocking asynchronous event bus with panic recovery.
type Bus struct {
	mu     sync.RWMutex
	subs   []namedSubscriber
	logger *slog.Logger
	wg     sync.WaitGroup
}

func NewBus(logger *slog.Logger) *Bus {
	if logger == nil {
		logger = slog.Default()
	}
	return &Bus{logger: logger}
}

func (b *Bus) Subscribe(name string, fn Subscriber) {
	if fn == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs = append(b.subs, namedSubscriber{name: name, fn: fn})
}

func (b *Bus) Publish(ev Event) {
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	b.mu.RLock()
	subs := make([]namedSubscriber, len(b.subs))
	copy(subs, b.subs)
	b.mu.RUnlock()

	for _, sub := range subs {
		b.wg.Add(1)
		go func(s namedSubscriber, event Event) {
			defer b.wg.Done()
			defer func() {
				if rec := recover(); rec != nil {
					b.logger.Error("event subscriber panic", "subscriber", s.name, "event", event.Type, "panic", rec)
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			s.fn(ctx, event)
		}(sub, ev)
	}
}

// Wait blocks until all in-flight subscriber goroutines complete.
func (b *Bus) Wait() {
	b.wg.Wait()
}

// SSEBroker fans out published events to connected Server-Sent Events clients.
type SSEBroker struct {
	mu      sync.RWMutex
	clients map[chan []byte]struct{}
}

func NewSSEBroker() *SSEBroker {
	return &SSEBroker{
		clients: make(map[chan []byte]struct{}),
	}
}

func (br *SSEBroker) Subscribe() (<-chan []byte, func()) {
	ch := make(chan []byte, 32)
	br.mu.Lock()
	br.clients[ch] = struct{}{}
	br.mu.Unlock()

	cancel := func() {
		br.mu.Lock()
		if _, ok := br.clients[ch]; ok {
			delete(br.clients, ch)
			close(ch)
		}
		br.mu.Unlock()
	}
	return ch, cancel
}

func (br *SSEBroker) ClientCount() int {
	br.mu.RLock()
	defer br.mu.RUnlock()
	return len(br.clients)
}

func (br *SSEBroker) HandleEvent(_ context.Context, ev Event) {
	data, err := json.Marshal(ev)
	if err != nil {
		return
	}
	frame := []byte(fmt.Sprintf("event: teamboard\ndata: %s\n\n", data))

	br.mu.RLock()
	defer br.mu.RUnlock()
	for ch := range br.clients {
		select {
		case ch <- frame:
		default:
			// Drop frame for slow client so publisher never blocks.
		}
	}
}
