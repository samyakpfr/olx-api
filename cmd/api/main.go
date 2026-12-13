package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/samyakpfr/olx/internal/config"
	"github.com/samyakpfr/olx/internal/db"
	"github.com/samyakpfr/olx/internal/handlers"
)

func main() {

	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}
	log.Println("database connected")

	fmt.Println("Starting the server")

	mux := http.NewServeMux()

	lh := handlers.NewListingHandler(db)

	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed %v", err)
	}
}
