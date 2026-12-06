package main

import (
	"net/http"
         "log"
		 "time"
		 "github.com/joho/godotenv"
		 "fmt"
		 "os"

)



func main(){

	err := godotenv.Load(".env")
	if err != nil{
		log.Fatal("Error loading the .env file")
	}
	
	fmt.Println("Starting the server")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json") //set first, as writeHeader sends *flushes* Header
		w.WriteHeader(http.StatusOK)

		w.Write([]byte(`{"status": "ok"}`))
	})

	srv := http.Server{
		Addr: ":" + os.Getenv("PORT"),
		Handler: mux,
		ReadTimeout: time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout: time.Second * 60,
	}

	
	if err := srv.ListenAndServe(); err != nil{
		log.Fatalf("Server failed %v", err)
	}
}

