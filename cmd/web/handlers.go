package main

import (
	"log"
	"net/http"
	"path"
	"text/template"

	"github.com/gorilla/websocket"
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
	Type string `json:"type"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

var upgrader = websocket.Upgrader{}

func (app *application) websocket(w http.ResponseWriter, r *http.Request) {
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Print("update err: ", err)
		return
	}
	defer c.Close()

	c.WriteJSON(Message{
		Type:       "init",
		Board:      app.game.Board,
		Population: app.game.Population,
		Generation: app.game.Generations,
	})

	var res Response

	for {
		err := c.ReadJSON(&res)
		if err != nil {
			log.Print("read err: ", err)
			break
		}

		if res.Type == "reset" {
			app.game.Reset()
			c.WriteJSON(Message{
				Type:       "reset",
				Board:      app.game.Board,
				Population: app.game.Population,
				Generation: app.game.Generations,
			})
		}

		if res.Type == "start" {
			go app.game.Start(func() {
				c.WriteJSON(Message{
					Type:       "next",
					Board:      app.game.Board,
					Population: app.game.Population,
					Generation: app.game.Generations,
				})
			})
		}

		if res.Type == "stop" {
			app.game.Stop()
		}

		if res.Type == "next" {
			app.game.NextGeneration()
			c.WriteJSON(Message{
				Type:       "next",
				Board:      app.game.Board,
				Population: app.game.Population,
				Generation: app.game.Generations,
			})
		}

		if res.Type == "update" {
			app.game.ToggleCell(res.X, res.Y)
			c.WriteJSON(Message{
				Type:       "update",
				Board:      app.game.Board,
				Population: app.game.Population,
				Generation: app.game.Generations,
			})
		}

		if res.Type == "reset" {
			app.game.Reset()
			c.WriteJSON(Message{
				Type:       "reset",
				Board:      app.game.Board,
				Population: app.game.Population,
				Generation: app.game.Generations,
			})
		}
	}
}
