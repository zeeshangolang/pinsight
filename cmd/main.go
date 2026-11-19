package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"pinterest/internal/model"

	_ "github.com/lib/pq"

	storage_go "github.com/supabase-community/storage-go"
)

type Application struct {
	log           *slog.Logger
	storageclient *storage_go.Client
	TPosts        *model.PostModel
}

func main() {

	stgcl := StorageClient()
	dsn := os.Getenv("neondb_dsn")
	db, err := OpenDb(dsn)
	if err != nil {
		fmt.Print(err)
	}

	logging := slog.New(slog.NewTextHandler(os.Stdout, nil))
	app := &Application{
		log:           logging,
		storageclient: stgcl,
		TPosts:        &model.PostModel{DB: db},
	}

	addr := ":8000"
	srv := &http.Server{
		Addr:    addr,
		Handler: app.Router(),
	}
	app.log.Info("server running", "addr", addr)
	err = srv.ListenAndServe()
	if err != nil {
		app.log.Info("error at server")
		return
	}
}

func OpenDb(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		fmt.Print("error at opening the dsn", err)
		return nil, err
	}
	if err = db.Ping(); err != nil {
		fmt.Print(err)
		return nil, err
	}
	fmt.Print("connection seems successful")
	return db, nil

}
