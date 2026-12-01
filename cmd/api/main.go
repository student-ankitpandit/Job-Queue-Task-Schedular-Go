package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/student-ankitpandit/job-queue-task-schedular/internal/config"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
)

func main() {
	cfg := config.LoadConfig()

	db, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}
	defer db.Close()

	fmt.Println("db connected successfully")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /task", func(w http.ResponseWriter, r *http.Request) {
		// Will implement the GET request for /task later
	})

	srv := http.Server{
		Addr:   ":8080",
		Handler: mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout: time.Second * 60,
	}

	log.Printf("server is up and running on port %s", srv.Addr)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}