package server

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"cronicle-go/internal/auth"
	"cronicle-go/internal/model"
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 16384,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type wsClient struct {
	hub        *WSHub
	conn       *websocket.Conn
	principal  *model.Principal
	send       chan []byte
	watchedJob string
	mu         sync.Mutex
}

// WSHub 管理全部已认证的原生 WebSocket 连接与按作业订阅的实时日志推送
type WSHub struct {
	authMgr *auth.Manager
	mu      sync.RWMutex
	clients map[*wsClient]bool
}

func NewWSHub(authMgr *auth.Manager) *WSHub {
	return &WSHub{
		authMgr: authMgr,
		clients: map[*wsClient]bool{},
	}
}

func (h *WSHub) HandleWS(w http.ResponseWriter, r *http.Request) {
	principal, _, err := h.authMgr.AuthenticateRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &wsClient{
		hub:       h,
		conn:      conn,
		principal: principal,
		send:      make(chan []byte, 128),
	}

	h.mu.Lock()
	h.clients[client] = true
	h.mu.Unlock()

	go client.writePump()
	go client.readPump()
}

func (h *WSHub) BroadcastEvent(eventType string, payload any) {
	msg, err := json.Marshal(map[string]any{
		"type": eventType,
		"data": payload,
	})
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		select {
		case c.send <- msg:
		default:
			// 发送缓冲区满时丢弃较旧的周期性广播，避免阻塞引擎
		}
	}
}

func (h *WSHub) BroadcastJobLog(jobID string, chunk string) {
	msg, err := json.Marshal(map[string]any{
		"type":   "job_log",
		"job_id": jobID,
		"chunk":  chunk,
	})
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		c.mu.Lock()
		watching := c.watchedJob == jobID
		c.mu.Unlock()
		if watching {
			select {
			case c.send <- msg:
			default:
			}
		}
	}
}

func (c *wsClient) remove() {
	c.hub.mu.Lock()
	if _, ok := c.hub.clients[c]; ok {
		delete(c.hub.clients, c)
		close(c.send)
	}
	c.hub.mu.Unlock()
	_ = c.conn.Close()
}

func (c *wsClient) readPump() {
	defer c.remove()
	c.conn.SetReadLimit(65536)
	_ = c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		return nil
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		var req struct {
			Type  string `json:"type"`
			JobID string `json:"job_id"`
		}
		if json.Unmarshal(raw, &req) != nil {
			continue
		}
		switch req.Type {
		case "watch_job":
			c.mu.Lock()
			c.watchedJob = req.JobID
			c.mu.Unlock()
		case "unwatch_job":
			c.mu.Lock()
			if c.watchedJob == req.JobID {
				c.watchedJob = ""
			}
			c.mu.Unlock()
		case "ping":
			pong, _ := json.Marshal(map[string]any{"type": "pong", "epoch": time.Now().Unix()})
			select {
			case c.send <- pong:
			default:
			}
		}
	}
}

func (c *wsClient) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
