package main

import "net/http"

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	app.RenderTmpl(w, r, "home.tmpl", http.StatusOK, nil)
}
