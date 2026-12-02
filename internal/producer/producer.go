package producer

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/student-ankitpandit/job-queue-task-schedular/internal/config"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/queue"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/scheduler"
)

type Jobs struct {
	ID           string
	Title        string
	Type         string
	Priority     int
	MaxAttempts   int
	CurrAttempts int
	JobStatus    string
	Payload      json.RawMessage
	CreatedAt    time.Time
}

func ProduceJobs(jobQueue queue.Queue, scheduler *scheduler.Scheduler) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var jobReq db.JobCreation

		err := ctx.ShouldBindJSON(&jobReq)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		cfg := config.LoadConfig()
		db, err := db.ConnectToDB(cfg.DatabaseURL)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer db.Close()

		rows, err := db.QueryContext(ctx.Request.Context(), `SELECT id, title, type, priority, max_retries, current_retries, job_status, payload, created_at 
		FROM jobs
		`)

		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		defer rows.Close()

		jobs := []Jobs{}

		for(rows.Next()) {
			var job Jobs
			err := rows.Scan(&job.ID, &job.Title, &job.Type, &job.Priority, &job.MaxAttempts, &job.CurrAttempts, &job.JobStatus, &job.Payload, &job.CreatedAt)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			jobs = append(jobs, job)
		}

		if err := rows.Err(); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, jobs)
	}
}