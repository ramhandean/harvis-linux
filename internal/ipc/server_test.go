package ipc_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/dean/harvis-linux/internal/ipc"
)

func TestIPCWebSocketHandshakeAndEvents(t *testing.T) {
	log, _ := zap.NewDevelopment()
	hub := ipc.NewHub(log)
	go hub.Run()

	srv := ipc.NewServer(hub, 19790, log)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("failed to connect websocket: %v", err)
	}
	defer conn.Close()

	// Broadcast an event from daemon
	hub.Send(ipc.EventStateChange, ipc.StateChangePayload{
		State:   ipc.StateIdle,
		Message: "ready",
	})

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, p, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("failed to read message: %v", err)
	}

	var evt ipc.Event
	if err := json.Unmarshal(p, &evt); err != nil {
		t.Fatalf("failed to unmarshal event: %v", err)
	}

	if evt.Type != ipc.EventStateChange {
		t.Fatalf("expected event type %s, got %s", ipc.EventStateChange, evt.Type)
	}
}
