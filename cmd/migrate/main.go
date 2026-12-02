package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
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
			if !errors.Is(err, migrate.ErrNoChange) {
				log.Fatalf("m.Up failed to apply migrations: %v", err)
			}
		}
	case "down":
		if err := m.Down(); err != nil {
			if !errors.Is(err, migrate.ErrNoChange) {
				log.Fatalf("m.Down failed to roll back migrations: %v", err)
			}
		}
	default:
		log.Fatalf("unknown command: %s", os.Args[1])
	}

	fmt.Println("migration completed successfully")
}
