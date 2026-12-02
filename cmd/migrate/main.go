package main

import (
	"log"
	"os"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/config"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: migrate <up | down>")
	}

	cfg := config.LoadConfig()

	m, err := migrate.New("file://migrations", cfg.DatabaseURL)

	if err != nil {
		log.Fatalf("migrate.new: %s", err)
	}

	switch os.Args[1] {
	case "up":
		if err := m.Up(); err != nil {
			log.Fatalf("m.Up failed to up the migrations: %v", err)
		}
	case "down":
		if err := m.Down(); err != nil {
			log.Fatalf("m.Down failed to down the migrations: %v", err)
		}
	default:
		log.Fatalf("unknown command: %s", os.Args[1])
	}

	fmt.Println("migration completed successfully")
}