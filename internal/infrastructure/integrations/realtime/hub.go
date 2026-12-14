package realtime

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
)

type SnapshotEncoder func(ctx context.Context) ([]byte, error)

type ServiceEncoder func(ctx context.Context, serviceID uuid.UUID) ([]byte, error)

type WikiEncoder func(ctx context.Context, event events.DomainEvent) ([]byte, error)

type client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

type Hub struct {
	snapshotEncoder SnapshotEncoder
	serviceEncoder  ServiceEncoder
	wikiEncoder     WikiEncoder

	mu      sync.RWMutex
	clients map[*client]struct{}

	register   chan *client
	unregister chan *client
}

func NewHub(snapshotEncoder SnapshotEncoder, serviceEncoder ServiceEncoder, wikiEncoder WikiEncoder) *Hub {
	return &Hub{
		snapshotEncoder: snapshotEncoder,
		serviceEncoder:  serviceEncoder,
		wikiEncoder:     wikiEncoder,
		clients:         make(map[*client]struct{}),
		register:        make(chan *client),
		unregister:      make(chan *client),
	}
}

//nolint:gocritic
func (h *Hub) handleEvent(ctx context.Context, event events.DomainEvent) {
	switch e := event.(type) {
	case events.ServiceStateUpdated:
		slog.Info("new event received",
			slog.Any("event", e),
		)
		h.broadcastService(ctx, e.ServiceID())
		return
	}

	if h.wikiEncoder == nil {
		return
	}
	payload, err := h.wikiEncoder(ctx, event)
	if err != nil {
		slog.ErrorContext(ctx, "ws: encode wiki update", logs.Error(err))
		return
	}
	if payload != nil {
		h.broadcast(payload)
	}
}

func (h *Hub) Run(ctx context.Context, eventSub repositories.EventSub) {
	for {
		select {
		case <-ctx.Done():
			h.closeAll()
			return
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = struct{}{}
			h.mu.Unlock()
			h.sendSnapshotToClient(ctx, c)
		case c := <-h.unregister:
			h.removeClient(c)
		case event := <-eventSub.Listen():
			h.handleEvent(ctx, event)
		}
	}
}

func (h *Hub) HandleConnection(conn *websocket.Conn) {
	c := &client{
		hub:  h,
		conn: conn,
		send: make(chan []byte, 16),
	}
	h.register <- c
	go c.WritePump()
	go c.ReadPump()
}

func (h *Hub) removeClient(c *client) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
	h.mu.Unlock()
}

func (h *Hub) closeAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		close(c.send)
		_ = c.conn.Close()
		delete(h.clients, c)
	}
}

func (h *Hub) sendSnapshotToClient(ctx context.Context, c *client) {
	payload, err := h.snapshotEncoder(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "ws: build snapshot", logs.Error(err))
		return
	}
	select {
	case c.send <- payload:
	default:
		h.unregister <- c
	}
}

func (h *Hub) broadcastService(ctx context.Context, serviceID uuid.UUID) {
	payload, err := h.serviceEncoder(ctx, serviceID)
	if err != nil {
		slog.ErrorContext(ctx, "ws: encode service update",
			slog.String("service_id", serviceID.String()),
			logs.Error(err),
		)
		return
	}
	h.broadcast(payload)
}

func (h *Hub) broadcast(payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for c := range h.clients {
		select {
		case c.send <- payload:
		default:
			go func(client *client) {
				h.unregister <- client
			}(c)
		}
	}
}

func (c *client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (c *client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			if _, err := w.Write(message); err != nil {
				_ = w.Close()
				return
			}
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
