package ws

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func Handler(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, _ := upgrader.Upgrade(w, r, nil)
		hub.clients[conn] = true

		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				delete(hub.clients, conn)
				return
			}
			hub.broadcast <- msg
			log.Println("WS msg:", string(msg))
		}
	}
}
