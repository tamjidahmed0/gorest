package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/coder/websocket"
)

func (h *Handler) HandleGroupChat(w http.ResponseWriter, r *http.Request) {
	// URL থেকে user_id নেওয়া (যেমন: /ws?user_id=tamjid_1)
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		log.Println("ws accept error:", err)
		return
	}

	log.Printf("[WS CONNECTED] user_id=%s | ip=%s", userID, r.RemoteAddr)

	defer func() {
		h.Hub.LeaveAll(conn)
		_ = conn.CloseNow()
		log.Printf("[WS DISCONNECTED] user_id=%s", userID)
	}()

	ctx := r.Context()

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			log.Printf("[WS READ END] user_id=%s | reason=%v", userID, err)
			break
		}

		log.Printf("[WS RECEIVED] user_id=%s | data=%s", userID, string(data))

		var msg WSMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			log.Printf("[WS INVALID JSON] user_id=%s | err=%v", userID, err)
			continue
		}

		switch msg.Type {
		case "join":
			h.Hub.Join(msg.Room, conn)
			log.Printf("[WS JOIN] user_id=%s joined room=%s", userID, msg.Room)
			h.Hub.Broadcast(msg.Room, WSMessage{
				Type:    "system",
				Room:    msg.Room,
				Sender:  userID,
				Content: userID + " joined the room",
			}, nil)

		case "leave":
			h.Hub.Leave(msg.Room, conn)
			log.Printf("[WS LEAVE] user_id=%s left room=%s", userID, msg.Room)
			h.Hub.Broadcast(msg.Room, WSMessage{
				Type:    "system",
				Room:    msg.Room,
				Sender:  userID,
				Content: userID + " left the room",
			}, nil)

		case "message":
			msg.Sender = userID // সার্ভার থেকেই আসল sender সেট করে দেওয়া ভালো
			log.Printf("[WS BROADCAST] room=%s | from=%s | content=%s", msg.Room, userID, msg.Content)
			h.Hub.Broadcast(msg.Room, msg, nil)
		}
	}
}