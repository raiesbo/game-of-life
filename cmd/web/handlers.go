package main

import (
	"log"
	"net/http"
	"path"
	"text/template"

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

type Message struct {
	Type       string   `json:"type"`
	Board      [][]bool `json:"board"`
	Population int      `json:"population"`
	Generation int      `json:"generation"`
}

type Response struct {
	Type       string `json:"type"`
	NumColumns int    `json:"numColumns"`
	NumRows    int    `json:"numRows"`
	X          int    `json:"x"`
	Y          int    `json:"y"`
}

var upgrader = websocket.Upgrader{}

func (app *application) websocket(w http.ResponseWriter, r *http.Request) {
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Print("upgrade err: ", err)
		return
	}
	defer c.Close()

	sendMessage := func(messageType string) {
		err := c.WriteJSON(Message{
			Type:       messageType,
			Board:      app.game.Board,
			Population: app.game.Population,
			Generation: app.game.Generations,
		})
		if err != nil {
			log.Print("write err: ", err)
			return
		}
	}

	var res Response

	for {
		err := c.ReadJSON(&res)
		if err != nil {
			log.Print("read err: ", err)
			break
		}

		if res.Type == "init" {
			app.game = game.NewGame(res.NumRows, res.NumColumns)
			sendMessage("init")
		}

		if res.Type == "reset" {
			app.game.Reset()
			sendMessage("reset")
		}

		if res.Type == "start" {
			go app.game.Start(func() {
				if app.game.Population > 0 {
					sendMessage("next")
				} else {
					sendMessage("stop")
				}
			})
		}

		if res.Type == "stop" {
			app.game.Stop()
			sendMessage("stop")
		}

		if res.Type == "next" {
			app.game.NextGeneration()
			sendMessage("next")
		}

		if res.Type == "update" {
			app.game.ToggleCell(res.X, res.Y)
			sendMessage("update")
		}

		if res.Type == "reset" {
			app.game.Reset()
			sendMessage("reset")
		}
	}
}
