package ws

import (
	"encoding/json"
	"fmt"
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

func (h *Hub) SendTo(fromUid uuid.UUID, msgType string, payload any, toUids ...*uuid.UUID) {
	fmt.Println("SendTo 1")
	message, err := json.Marshal(map[string]any{
		"type":    msgType,
		"payload": payload,
	})
	fmt.Println("SendTo 2")
	if err != nil {
		return
	}
	fmt.Println("SendTo 3")
	h.mu.Lock()
	fmt.Println("SendTo 4")
	defer h.mu.Unlock()
	fmt.Println("SendTo 5")

	for s := range h.conns {
		fmt.Println("SendTo 61")
		if s.uid == fromUid {
			continue
		}
		fmt.Println("SendTo 62")

		for _, u := range toUids {
			fmt.Println("SendTo 631")
			if u != nil && *u == s.uid {
				fmt.Println("SendTo 6321")
				if err := s.write(message); err != nil {
					fmt.Println("SendTo 6322")
					go h.remove(s)
				}
				fmt.Println("SendTo 6323")
				break
			}
			fmt.Println("SendTo 633")
		}
	}
	fmt.Println("SendTo 7")
}
