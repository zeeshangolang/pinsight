package main

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"strconv"
	"time"
)

func (app *Application) SeeJson(w http.ResponseWriter, r *http.Request) {

	fmt.Fprint(w, string("dde"))
}

func (app *Application) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	files := []string{
		"./ui/html/base.html",
		"./ui/html/pages/home.html",
	}
	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.log.Info("error at Home parsing files  ", "err", err)
		return
	}
	posts, err := app.TPosts.GetLatest()
	if err != nil {
		fmt.Print(err)
		return
	}
	posttempl := TemplateData{Posts: posts}

	err = ts.ExecuteTemplate(w, "base", posttempl)
	if err != nil {
		app.log.Info("error at Home executing files ", "err", err)
		return
	}
}

func (app *Application) SinglePost(w http.ResponseWriter, r *http.Request) {

	files := []string{
		"./ui/html/base.html",
		"./ui/html/pages/post.html",
	}
	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.log.Info("err", "error", err)
		return
	}

	param := r.PathValue("id")
	id, err := strconv.Atoi(param)
	if err != nil || id < 1 {

		http.Error(w, "really bad request", http.StatusBadRequest)
		return
	}

	embeddings, err := app.TPosts.GetembeddingsFromaPost(id)
	if err != nil {
		fmt.Print("failed to get embeddings", err)
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}

	posts, err := app.TPosts.GetPostS(embeddings)
	if err != nil {
		fmt.Print("failed to get embeddings", err)
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	data := TemplateData{Posts: posts}
	err = ts.ExecuteTemplate(w, "base", data)
}

func (app *Application) Posts(w http.ResponseWriter, r *http.Request) {
	files := []string{
		"./ui/html/base.html",
		"./ui/html/pages/upload.html",
	}
	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.log.Info("error at posts parsing", err)
		return
	}
	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.log.Info("error at posts executing", err)
		return
	}
}

func (app *Application) UploaPost(w http.ResponseWriter, r *http.Request) {

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		fmt.Print(err)

	}

	title := r.PostForm.Get("title")

	desc := r.PostForm.Get("desc")
	image, header, err := r.FormFile("img")

	if err != nil {
		fmt.Print(err)
		return
	}

	defer image.Close()
	filename := fmt.Sprintf("%d-%s", time.Now().Unix(), header.Filename)

	data, err := io.ReadAll(image)
	if err != nil {
		fmt.Print("error", err)
		return
	}

	//https://vihkqmcasjuwhgyycteg.supabase.co/storage/v1/object/public/newb/1794976266-Scarlet%20Fury_%20Ferrari%20F1%20Dominance%20in%20Motion.jfif
	dbfilelink := fmt.Sprintf("%s%s", "https://vihkqmcasjuwhgyycteg.supabase.co/storage/v1/object/public/newb/", filename)

	//-------------------------Upload to supabse -------------------------------

	go app.UploadFiles(data, filename)

	//----------------uplaod to jina_v2-----------------------
	body, err := app.Bighelper(data)
	if err != nil {
		fmt.Print("err", err)
		return
	}

	embeddings, err := app.GiveEmbeddings(body)
	if err != nil {
		fmt.Print("err", err)
		return
	}
	id, err := app.TPosts.INsertPost(title, desc, dbfilelink, embeddings)
	if err != nil {
		app.log.Info("errshwbe\n", "err", err)
		return
	}

	fmt.Print("ook", id)
}
