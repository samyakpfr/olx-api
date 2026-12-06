package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/samyakpfr/olx/internal/config"
)



func main(){

	cfg := config.MustLoad() //
	
	fmt.Println("Starting the server")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json") //set first, as writeHeader sends *flushes* Header
		w.WriteHeader(http.StatusOK)

		w.Write([]byte(`{"status": "okay"}`))
	})

	srv := http.Server{
		Addr: ":" + cfg.Port,
		Handler: mux,
		ReadTimeout: time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout: time.Second * 60,
	}

	
	if err := srv.ListenAndServe(); err != nil{
		log.Fatalf("Server failed %v", err)
	}
}

