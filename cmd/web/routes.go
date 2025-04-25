package main

import "net/http"

// getRoutes returns all the applications routes
func (app *application) getRoutes() http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("templates/static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	mux.HandleFunc("GET /{$}", app.home)

	mux.HandleFunc("GET /ws", app.websocket)

	return mux
}
