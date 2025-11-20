package ws

import "github.com/gorilla/websocket"

type Hub struct {
	clients   map[*websocket.Conn]bool
	broadcast chan []byte
}

func NewHub() *Hub {
	return &Hub{
		clients:   make(map[*websocket.Conn]bool),
		broadcast: make(chan []byte),
	}
}

func (h *Hub) Run() {
	for {
		msg := <-h.broadcast
		for client := range h.clients {
			client.WriteMessage(websocket.TextMessage, msg)
		}
	}
}
