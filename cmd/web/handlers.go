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
		// ...
		return
	}

	tmpl.Execute(w, nil)

	// template.ParseFS(fs.ReadDirFile{"/home.html"})
	// app.RenderTmpl(w, r, "home.tmpl", http.StatusOK, nil)
}

type Message struct {
	Type  string
	Board [][]bool
}

var upgrader = websocket.Upgrader{}

func (app *application) websocket(w http.ResponseWriter, r *http.Request) {
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Print("update err: ", err)
		return
	}
	defer c.Close()

	c.WriteJSON(Message{Type: "init", Board: app.game.Board})

	for {
		mt, message, err := c.ReadMessage()
		if err != nil {
			log.Print("read err: ", err)
			break
		}

		log.Println(mt, message, err)
	}

}
