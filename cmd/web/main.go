package main

import (
	"log"
	"net/http"

	"github.com/raiesbo/game-of-life/internal/game"
	"github.com/raiesbo/servertools"
)

type application struct {
	servertools.Tools
	game *game.Game
}

func main() {
	app := application{
		Tools: servertools.Tools{
			TmplsDir:    "../../templates/html/pages",
			BaseTmplDir: "../../templates/html/layout.tmpl",
		},
		game: game.NewGame(12, 25),
	}

	if err := http.ListenAndServe(":4040", app.getRoutes()); err != nil {
		log.Fatal(err)
	}
}
