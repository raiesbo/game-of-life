package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func dial(t *testing.T) *websocket.Conn {
	t.Helper()
	app := &application{}
	srv := httptest.NewServer(app.getRoutes())
	t.Cleanup(srv.Close)

	c, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func roundTrip(t *testing.T, c *websocket.Conn, msg clientMessage) serverMessage {
	t.Helper()
	if err := c.WriteJSON(msg); err != nil {
		t.Fatal(err)
	}
	var res serverMessage
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if err := c.ReadJSON(&res); err != nil {
		t.Fatal(err)
	}
	return res
}

func Test_WebsocketSession(t *testing.T) {
	c := dial(t)

	res := roundTrip(t, c, clientMessage{Type: "init", NumRows: 10, NumColumns: 20})
	if len(res.Board) != 10 || len(res.Board[0]) != 20 {
		t.Fatalf("unexpected board size %vx%v", len(res.Board), len(res.Board[0]))
	}

	// Blinker, which never dies out.
	res = roundTrip(t, c, clientMessage{Type: "set", Alive: true, Cells: [][2]int{{5, 4}, {5, 5}, {5, 6}}})
	if res.Population != 3 {
		t.Fatalf("expected population 3, got %v", res.Population)
	}

	res = roundTrip(t, c, clientMessage{Type: "speed", Interval: 1})
	if res.Interval != minInterval.Milliseconds() {
		t.Fatalf("expected interval to be clamped to %v, got %v", minInterval.Milliseconds(), res.Interval)
	}

	res = roundTrip(t, c, clientMessage{Type: "start"})
	if !res.Running {
		t.Fatal("expected the game to be running")
	}

	// Edit and resize while the loop is writing generations concurrently.
	for range 5 {
		c.WriteJSON(clientMessage{Type: "set", Alive: true, Cells: [][2]int{{0, 0}}})
		c.WriteJSON(clientMessage{Type: "resize", NumRows: 12, NumColumns: 22})
	}

	// Wait for at least one automatic generation before stopping.
	for {
		var msg serverMessage
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		if err := c.ReadJSON(&msg); err != nil {
			t.Fatal(err)
		}
		if msg.Type == "next" {
			break
		}
	}

	if err := c.WriteJSON(clientMessage{Type: "stop"}); err != nil {
		t.Fatal(err)
	}
	for {
		var msg serverMessage
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		if err := c.ReadJSON(&msg); err != nil {
			t.Fatal(err)
		}
		if msg.Type == "stop" {
			if msg.Running || msg.Generation == 0 || len(msg.Board) != 12 {
				t.Fatalf("unexpected state after stop: running=%v generation=%v rows=%v", msg.Running, msg.Generation, len(msg.Board))
			}
			break
		}
	}

	res = roundTrip(t, c, clientMessage{Type: "reset"})
	if res.Generation != 0 || res.Population == 0 {
		t.Fatalf("reset should restore generation 0, got generation %v population %v", res.Generation, res.Population)
	}

	res = roundTrip(t, c, clientMessage{Type: "clear"})
	if res.Population != 0 {
		t.Fatalf("clear should empty the board, got population %v", res.Population)
	}
}
