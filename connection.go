package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second    // max time to write a message to the peer
	pongWait       = 60 * time.Second    // max time to read the next pong from the peer
	pingPeriod     = (pongWait * 9) / 10 // send pings at this interval (must be < pongWait)
	maxMessageSize = 4 * 1024 * 1024     // 4MB max for attachments
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024 * 64,
	WriteBufferSize: 1024 * 64,
	// Allow all origins in this demo; restrict in production.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Connection wraps a gorilla WebSocket conn with read/write helpers.
type Connection struct {
	ws *websocket.Conn
}

// readPump pumps messages from the WebSocket into the hub's broadcast channel.
// Runs in its own goroutine; exits when the connection is closed.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.ws.Close()
	}()

	c.conn.ws.SetReadLimit(maxMessageSize)
	c.conn.ws.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.ws.SetPongHandler(func(string) error {
		c.conn.ws.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, raw, err := c.conn.ws.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseGoingAway,
				websocket.CloseAbnormalClosure) {
				log.Printf("read error (%s): %v", c.username, err)
			}
			break
		}

		// Parse the incoming JSON payload
		var incoming Message
		if err := json.Unmarshal(raw, &incoming); err != nil {
			continue
		}

		if incoming.Type == "switch_channel" {
			c.hub.changeChannel <- changeChannelReq{
				client:     c,
				newChannel: incoming.Channel,
			}
			continue
		}

		if incoming.Text == "" && incoming.Attachment == nil {
			continue
		}

		c.hub.broadcast <- Message{
			Type:       "message",
			Username:   c.username,
			Text:       incoming.Text,
			Timestamp:  time.Now(),
			Channel:    c.channel,
			Attachment: incoming.Attachment,
		}
	}
}

// writePump pumps messages from the client's send channel to the WebSocket.
// Runs in its own goroutine; keeps the connection alive with pings.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.ws.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.conn.ws.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub closed the channel
				c.conn.ws.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			data, err := json.Marshal(msg)
			if err != nil {
				log.Printf("json marshal error: %v", err)
				continue
			}
			if err := c.conn.ws.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.ws.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ServeWs upgrades an HTTP request to a WebSocket, registers the new client
// with the hub, and launches its read/write goroutines.
func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	if username == "" {
		http.Error(w, "username query param required", http.StatusBadRequest)
		return
	}

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade error: %v", err)
		return
	}

	client := &Client{
		hub:      hub,
		conn:     &Connection{ws: ws},
		send:     make(chan Message, 64),
		username: username,
	}

	hub.register <- client

	// Each client gets exactly two goroutines
	go client.writePump()
	go client.readPump()
}
