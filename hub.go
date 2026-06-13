package main

import (
	"log"
	"sync"
	"time"
)

// Attachment represents a file attached to a message
type Attachment struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Data string `json:"data"` // base64 encoded data
}

// Message holds a chat message with metadata
type Message struct {
	Username   string      `json:"username"`
	Text       string      `json:"text"`
	Timestamp  time.Time   `json:"timestamp"`
	Type       string      `json:"type"` // "message" | "join" | "leave" | "system"
	Channel    string      `json:"channel"`
	Attachment *Attachment `json:"attachment,omitempty"`
}

// Client represents a connected WebSocket client
type Client struct {
	hub      *Hub
	conn     *Connection
	send     chan Message
	username string
	channel  string
}

type changeChannelReq struct {
	client     *Client
	newChannel string
}

// Hub maintains all active clients and broadcasts messages
type Hub struct {
	channels      map[string]map[*Client]bool
	broadcast     chan Message
	register      chan *Client
	unregister    chan *Client
	changeChannel chan changeChannelReq
	mu            sync.RWMutex
}

func newHub() *Hub {
	return &Hub{
		channels:      make(map[string]map[*Client]bool),
		broadcast:     make(chan Message, 256),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		changeChannel: make(chan changeChannelReq),
	}
}

// Run is the Hub's main event loop — a single goroutine handles all state mutations
// which eliminates the need for locks on the clients map itself.
func (h *Hub) Run() {
	for {
		select {

		case client := <-h.register:
			if client.channel == "" {
				client.channel = "general"
			}
			if h.channels[client.channel] == nil {
				h.channels[client.channel] = make(map[*Client]bool)
			}
			h.channels[client.channel][client] = true
			log.Printf("[+] %s joined %s", client.username, client.channel)

			// Announce join to everyone in the channel
			h.broadcast <- Message{
				Type:      "join",
				Username:  client.username,
				Text:      client.username + " joined the channel",
				Timestamp: time.Now(),
				Channel:   client.channel,
			}

		case client := <-h.unregister:
			if clients, ok := h.channels[client.channel]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.send)
					log.Printf("[-] %s left %s", client.username, client.channel)
					if len(clients) == 0 {
						delete(h.channels, client.channel)
					}

					h.broadcast <- Message{
						Type:      "leave",
						Username:  client.username,
						Text:      client.username + " left the channel",
						Timestamp: time.Now(),
						Channel:   client.channel,
					}
				}
			}

		case req := <-h.changeChannel:
			client := req.client
			oldChannel := client.channel
			if clients, ok := h.channels[oldChannel]; ok {
				delete(clients, client)
				if len(clients) == 0 {
					delete(h.channels, oldChannel)
				}
				h.broadcast <- Message{
					Type:      "leave",
					Username:  client.username,
					Text:      client.username + " left the channel",
					Timestamp: time.Now(),
					Channel:   oldChannel,
				}
			}
			
			client.channel = req.newChannel
			if h.channels[client.channel] == nil {
				h.channels[client.channel] = make(map[*Client]bool)
			}
			h.channels[client.channel][client] = true
			log.Printf("[~] %s switched to %s", client.username, client.channel)

			h.broadcast <- Message{
				Type:      "join",
				Username:  client.username,
				Text:      client.username + " joined the channel",
				Timestamp: time.Now(),
				Channel:   client.channel,
			}

		case msg := <-h.broadcast:
			// Fan-out: send to every connected client in the target channel
			targetChannel := msg.Channel
			if targetChannel == "" {
				targetChannel = "general"
			}
			if clients, ok := h.channels[targetChannel]; ok {
				for client := range clients {
					select {
					case client.send <- msg:
					default:
						// Client's send buffer is full — assume dead, drop it
						delete(clients, client)
						close(client.send)
						log.Printf("[!] dropped slow client %s from %s", client.username, client.channel)
					}
				}
				if len(clients) == 0 {
					delete(h.channels, targetChannel)
				}
			}
		}
	}
}

// OnlineCount returns the current number of connected clients globally (thread-safe read).
func (h *Hub) OnlineCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	count := 0
	for _, clients := range h.channels {
		count += len(clients)
	}
	return count
}
