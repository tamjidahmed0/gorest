package handler

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type WSMessage struct {
	Type    string `json:"type"`    // "join", "leave", "message"
	Room    string `json:"room"`    // গ্রুপের নাম বা আইডি
	Sender  string `json:"sender"`  // ইউজারের নাম বা আইডি
	Content string `json:"content"` // মেসেজ টেক্সট
}

type Hub struct {
	mu    sync.RWMutex
	rooms map[string]map[*websocket.Conn]bool
}

func NewHub() *Hub {
	return &Hub{
		rooms: make(map[string]map[*websocket.Conn]bool),
	}
}

// গ্রুপে জয়েন করা (Socket.IO এর socket.join এর মতো)
func (hub *Hub) Join(room string, conn *websocket.Conn) {
	hub.mu.Lock()
	defer hub.mu.Unlock()

	if hub.rooms[room] == nil {
		hub.rooms[room] = make(map[*websocket.Conn]bool)
	}
	hub.rooms[room][conn] = true
}

// গ্রুপ থেকে বের হওয়া (Socket.IO এর socket.leave এর মতো)
func (hub *Hub) Leave(room string, conn *websocket.Conn) {
	hub.mu.Lock()
	defer hub.mu.Unlock()

	if conns, ok := hub.rooms[room]; ok {
		delete(conns, conn)
		if len(conns) == 0 {
			delete(hub.rooms, room)
		}
	}
}

// কানেকশন বন্ধ হলে সব গ্রুপ থেকে সরিয়ে ফেলা
func (hub *Hub) LeaveAll(conn *websocket.Conn) {
	hub.mu.Lock()
	defer hub.mu.Unlock()

	for room, conns := range hub.rooms {
		if conns[conn] {
			delete(conns, conn)
			if len(conns) == 0 {
				delete(hub.rooms, room)
			}
		}
	}
}

// নির্দিষ্ট গ্রুপের সবাইকে মেসেজ পাঠানো (io.to(room).emit এর মতো)
func (hub *Hub) Broadcast(room string, msg WSMessage, exclude *websocket.Conn) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	hub.mu.RLock()
	conns := make([]*websocket.Conn, 0, len(hub.rooms[room]))
	for c := range hub.rooms[room] {
		if c == exclude {
			continue
		}
		conns = append(conns, c)
	}
	hub.mu.RUnlock()

	for _, c := range conns {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = c.Write(ctx, websocket.MessageText, data)
		cancel()
	}
}