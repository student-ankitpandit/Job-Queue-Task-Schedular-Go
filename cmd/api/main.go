package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/config"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/dlq"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/executor"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/producer"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/queue"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/scheduler"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/worker"
)
var mux = http.NewServeMux()

func main() {
	cfg := config.LoadConfig()
	router := gin.Default()

	db, err := db.ConnectToDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}
	defer db.Close()

	fmt.Println("db connected successfully")

	jobQueue := queue.NewQueue(30)
	scheduler := scheduler.NewScheduler()
	defer scheduler.Stop()
	executor := executor.NewExecutor()
	deadLetterQueue := dlq.NewDeadLetterQueue()

	if err := executor.RegisterExecutor("LOG", func(jrm json.RawMessage) error {
		var data struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(jrm, &data); err != nil {
			return err
		}
		fmt.Printf("Processed the job: %s\n", data.Message)
		return nil
	}); err != nil {
		log.Fatalf("LOG.executor.register: %v", err)
	}

	go scheduler.Run(jobQueue)

	workerCount := 4
	for i := 0; i < workerCount; i++ {
		w := worker.NewWorker(
			jobQueue,
			executor,
			scheduler,
			deadLetterQueue,
		)

		go w.Start()
	}

	srv := http.Server{
		Addr: ":" + cfg.Port,
		Handler: mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout: time.Second * 60,
	}
	
	router.POST("/jobs", producer.ProduceJobs(jobQueue, scheduler))
	
	serverErrors := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil {
			serverErrors <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <- quit:
		fmt.Println("shutting down the server...", err)
	case err := <- serverErrors:
		log.Printf("server failed to start: %v", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server forced to shutdown: %v", err)
	}
}