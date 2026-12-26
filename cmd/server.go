package main

import "net/http"

func (app *Application) Router() http.Handler {

	servermux := http.NewServeMux()

	fp := http.FileServer(http.Dir("./ui/static/"))
	servermux.Handle("/static/", http.StripPrefix("/static/", fp))
	servermux.HandleFunc("/posts", app.Posts)
	servermux.HandleFunc("POST /posts", app.UploaPost)
	servermux.HandleFunc("/posts/{id}", app.SinglePost)
	servermux.HandleFunc("/", app.Home)
	return servermux

}
