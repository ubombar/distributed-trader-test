package eventbus

import (
	"sync"

	"twitter-design/internal/api"
)

var TopicBufferSize = 32

type message struct {
	topic string
	event api.Event
}

type Handler struct {
	ch <-chan message
}

var (
	mu          sync.RWMutex
	subscribers = make(map[string][]chan message)
)

// Next blocks until an event arrives
func (h *Handler) Next() (string, api.Event) {
	msg := <-h.ch
	return msg.topic, msg.event
}

func Subscribe(topics ...string) *Handler {
	ch := make(chan message, TopicBufferSize*len(topics))

	mu.Lock()
	defer mu.Unlock()

	seen := make(map[string]struct{})

	for _, topic := range topics {
		if _, ok := seen[topic]; ok {
			continue
		}
		seen[topic] = struct{}{}

		subscribers[topic] = append(subscribers[topic], ch)
	}

	return &Handler{ch: ch}
}

func Publish(topic string, event api.Event) {
	mu.RLock()
	subs := subscribers[topic]
	mu.RUnlock()

	if len(subs) == 0 {
		return
	}

	msg := message{
		topic: topic,
		event: event,
	}

	for _, sub := range subs {
		sub <- msg
	}
}
