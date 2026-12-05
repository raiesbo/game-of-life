package main

import (
	"log"
	"net/http"
	"path"
	"sync"
	"text/template"
	"time"

	"github.com/gorilla/websocket"
	"github.com/raiesbo/game-of-life/internal/game"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	fp := path.Join("templates", "static", "index.html")
	tmpl, err := template.ParseFiles(fp)
	if err != nil {
		log.Println("Home page err: ", err)
		return
	}

	tmpl.Execute(w, nil)
}

const (
	maxBoardSide    = 400
	minInterval     = 16 * time.Millisecond
	maxInterval     = 2 * time.Second
	defaultInterval = 200 * time.Millisecond
	defaultDensity  = 0.25
)

// serverMessage is the state sent to the client after every change.
type serverMessage struct {
	Type       string   `json:"type"`
	Board      [][]bool `json:"board"`
	Population int      `json:"population"`
	Generation int      `json:"generation"`
	Running    bool     `json:"running"`
	Interval   int64    `json:"interval"`
}

// clientMessage is a command sent by the client.
type clientMessage struct {
	Type       string   `json:"type"`
	NumColumns int      `json:"numColumns"`
	NumRows    int      `json:"numRows"`
	X          int      `json:"x"`
	Y          int      `json:"y"`
	Cells      [][2]int `json:"cells"`
	Alive      bool     `json:"alive"`
	Interval   int64    `json:"interval"`
	Density    float64  `json:"density"`
}

// session holds the game of a single websocket connection.
type session struct {
	conn *websocket.Conn

	// mu guards every field below and serialises writes to conn.
	mu       sync.Mutex
	game     *game.Game
	running  bool
	stop     chan struct{}
	interval time.Duration
}

// send writes the current state to the client. Must be called with s.mu held.
func (s *session) send(messageType string) {
	err := s.conn.WriteJSON(serverMessage{
		Type:       messageType,
		Board:      s.game.Board,
		Population: s.game.Population,
		Generation: s.game.Generations,
		Running:    s.running,
		Interval:   s.interval.Milliseconds(),
	})
	if err != nil {
		log.Print("write err: ", err)
	}
}

// startLocked starts the automatic generation loop. Must be called with s.mu held.
func (s *session) startLocked() {
	if s.running || s.game.Population == 0 {
		return
	}
	s.running = true
	s.stop = make(chan struct{})
	go s.loop(s.stop)
}

// stopLocked stops the automatic generation loop. Must be called with s.mu held.
func (s *session) stopLocked() {
	if !s.running {
		return
	}
	s.running = false
	close(s.stop)
}

func (s *session) loop(stop chan struct{}) {
	for {
		s.mu.Lock()
		interval := s.interval
		s.mu.Unlock()

		select {
		case <-stop:
			return
		case <-time.After(interval):
		}

		s.mu.Lock()
		select {
		case <-stop:
			s.mu.Unlock()
			return
		default:
		}

		s.game.NextGeneration()
		if s.game.Population == 0 {
			s.stopLocked()
		}
		s.send("next")
		s.mu.Unlock()
	}
}

func clamp[T int | time.Duration](v, lo, hi T) T {
	return max(lo, min(v, hi))
}

var upgrader = websocket.Upgrader{}

func (app *application) websocket(w http.ResponseWriter, r *http.Request) {
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Print("upgrade err: ", err)
		return
	}
	defer c.Close()

	s := &session{conn: c, interval: defaultInterval}
	defer func() {
		s.mu.Lock()
		s.stopLocked()
		s.mu.Unlock()
	}()

	for {
		var msg clientMessage
		if err := c.ReadJSON(&msg); err != nil {
			if !websocket.IsCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Print("read err: ", err)
			}
			return
		}

		s.mu.Lock()
		s.handle(msg)
		s.mu.Unlock()
	}
}

// handle applies a client command and replies with the new state. Must be called with s.mu held.
func (s *session) handle(msg clientMessage) {
	rows := clamp(msg.NumRows, 1, maxBoardSide)
	cols := clamp(msg.NumColumns, 1, maxBoardSide)

	if s.game == nil {
		// The first message must create the board.
		if msg.Type != "init" && msg.Type != "resize" {
			return
		}
		s.game = game.NewGame(rows, cols)
		s.send("init")
		return
	}

	switch msg.Type {
	case "init":
		s.stopLocked()
		s.game = game.NewGame(rows, cols)
	case "resize":
		s.game.Resize(rows, cols)
	case "start":
		s.startLocked()
	case "stop":
		s.stopLocked()
	case "next":
		s.stopLocked()
		s.game.NextGeneration()
	case "reset":
		s.stopLocked()
		s.game.Reset()
	case "clear":
		s.stopLocked()
		s.game.Clear()
	case "random":
		s.stopLocked()
		density := msg.Density
		if density <= 0 || density > 1 {
			density = defaultDensity
		}
		s.game.Randomize(density)
	case "update":
		s.game.ToggleCell(msg.X, msg.Y)
	case "set":
		for _, cell := range msg.Cells {
			s.game.SetCell(cell[0], cell[1], msg.Alive)
		}
	case "speed":
		s.interval = clamp(time.Duration(msg.Interval)*time.Millisecond, minInterval, maxInterval)
	default:
		return
	}

	s.send(msg.Type)
}
