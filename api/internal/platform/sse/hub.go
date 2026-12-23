package sse

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type Broadcaster interface {
	Broadcast(eventType string, data any)
}

type client struct {
	ch chan []byte
}

type Hub struct {
	mu      sync.RWMutex
	clients map[*client]struct{}
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*client]struct{}),
	}
}

func (h *Hub) addClient(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = struct{}{}
}

func (h *Hub) removeClient(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.ch)
	}
}

func (h *Hub) Broadcast(eventType string, data any) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Printf("SSE marshal error for %s: %v", eventType, err)
		return
	}

	message := []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", eventType, jsonData))

	h.mu.RLock()
	defer h.mu.RUnlock()

	for cl := range h.clients {
		select {
		case cl.ch <- message:
		default:
			log.Printf("SSE client channel full, dropping %s event", eventType)
		}
	}
}

func (h *Hub) ServeHTTP(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	cl := &client{ch: make(chan []byte, 16)}
	h.addClient(cl)
	defer h.removeClient(cl)

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	ctx := c.Request.Context()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-ctx.Done():
			return false
		case msg, ok := <-cl.ch:
			if !ok {
				return false
			}
			_, err := w.Write(msg)
			return err == nil
		case <-ticker.C:
			_, err := w.Write([]byte(":keepalive\n\n"))
			return err == nil
		}
	})
}
