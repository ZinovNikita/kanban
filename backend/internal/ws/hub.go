package ws

import (
	"encoding/json"
	"slices"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type connState struct {
	conn *websocket.Conn
	wmu  sync.Mutex // gorilla запрещает параллельные Write на одном conn
	uid  uuid.UUID
}

func (s *connState) write(data []byte) error {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	return s.conn.WriteMessage(websocket.TextMessage, data)
}

type Hub struct {
	mu    sync.Mutex
	conns map[*connState]struct{}
}

func NewHub() *Hub {
	return &Hub{conns: make(map[*connState]struct{})}
}

func (h *Hub) add(s *connState) {
	h.mu.Lock()
	h.conns[s] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) remove(s *connState) {
	h.mu.Lock()
	delete(h.conns, s)
	h.mu.Unlock()
	s.conn.Close()
}

func (s *connState) ping() error {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	return s.conn.WriteMessage(websocket.PingMessage, nil)
}

func (h *Hub) SendTo(fromUid uuid.UUID, msgType string, payload any, toUids ...uuid.UUID) {
	to := make([]uuid.UUID, 0, len(toUids))
	for _, u := range toUids {
		if u != uuid.Nil {
			to = append(to, u)
		}
	}
	if len(to) == 0 {
		return
	}

	message, err := json.Marshal(map[string]any{
		"type":    msgType,
		"payload": payload,
	})
	if err != nil {
		return
	}
	h.mu.Lock()

	var dead []*connState
	for s := range h.conns {
		if s.uid == fromUid || !slices.Contains(to, s.uid) {
			continue
		}
		if err := s.write(message); err != nil {
			dead = append(dead, s)
		}
	}

	h.mu.Unlock()

	for _, s := range dead {
		h.remove(s)
	}

}
