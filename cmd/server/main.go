package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/southclementide/web-webnoti/api"
	"github.com/southclementide/web-webnoti/database"
)

func main() {
	db, err := database.New("sqlite", "./data/data.sqlite3")
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	server := api.NewServer(db)

	r := chi.NewMux()
	api.RegisterOpenAPIRoute(r)

	h := api.HandlerFromMux(server, r)

	s := &http.Server{
		Handler: h,
		Addr:    "0.0.0.0:8080",
	}

	if err := s.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
