package ws_test

import (
	"testing"
	"time"

	"go-exam/internal/di"

	"github.com/gorilla/websocket"
)

func TestWebSocket(t *testing.T) {
	c := di.NewTestContainer()
	srv := c.NewTestServer()
	defer srv.Close()

	wsURL := "ws" + srv.URL[4:] + "/ws/"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("connect error: %v", err)
	}

	msg := "hello"
	conn.WriteMessage(websocket.TextMessage, []byte(msg))

	conn.SetReadDeadline(time.Now().Add(time.Second))

	_, recv, _ := conn.ReadMessage()
	if string(recv) != msg {
		t.Fatalf("expected %s, got %s", msg, recv)
	}
}
