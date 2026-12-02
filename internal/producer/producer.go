package producer

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/scheduler"
)

const defaultMaxAttempts = 3

func ProduceJobs(database *sql.DB, jobScheduler *scheduler.Scheduler) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var request db.JobCreation
		if err := ctx.ShouldBindJSON(&request); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		job, err := newJob(request)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		_, err = database.ExecContext(ctx.Request.Context(), `
			INSERT INTO jobs (
				id, title, type, priority, max_retries, current_retries,
				job_status, payload, created_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9)
		`, job.ID, job.Title, job.Type, job.Priority, job.MaxAttempts,
			job.CurrAttempts, job.JobStatus, string(job.Payload), job.CreatedAt)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if err := jobScheduler.ScheduleQueueJob(job); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusCreated, job)
	}
}

func ListJobs(database *sql.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		rows, err := database.QueryContext(ctx.Request.Context(), `
			SELECT id, title, type, priority, max_retries, current_retries,
			job_status, payload, created_at
			FROM jobs
			ORDER BY created_at DESC
		`)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		jobs := make([]db.Job, 0)
		for rows.Next() {
			var job db.Job
			var payload []byte
			if err := rows.Scan(
				&job.ID, &job.Title, &job.Type, &job.Priority, &job.MaxAttempts,
				&job.CurrAttempts, &job.JobStatus, &payload, &job.CreatedAt,
			); err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			job.Payload = payload
			jobs = append(jobs, job)
		}
		if err := rows.Err(); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, jobs)
	}
}

func newJob(request db.JobCreation) (db.Job, error) {
	title := strings.TrimSpace(request.Title)
	if title == "" {
		return db.Job{}, fmt.Errorf("title is required")
	}
	jobType := strings.ToUpper(strings.TrimSpace(request.Type))
	if jobType != "PRINT" {
		return db.Job{}, fmt.Errorf("job_type must be PRINT")
	}
	var payloadFields map[string]json.RawMessage
	if len(request.Payload) == 0 || json.Unmarshal(request.Payload, &payloadFields) != nil || payloadFields == nil {
		return db.Job{}, fmt.Errorf("payload must be a JSON object")
	}

	priority := db.Priority(strings.ToLower(strings.TrimSpace(string(request.Priority))))
	switch priority {
	case db.LowPriority, db.MediumPriority, db.HighPriority:
	default:
		return db.Job{}, fmt.Errorf("priority must be LOW, MEDIUM, or HIGH")
	}

	status := db.Status(strings.ToLower(strings.TrimSpace(string(request.JobStatus))))
	if status == "" {
		status = db.StatusPending
	}
	if status != db.StatusPending {
		return db.Job{}, fmt.Errorf("new jobs must have PENDING status")
	}

	maxAttempts := request.MaxAttempts
	if maxAttempts == 0 {
		maxAttempts = defaultMaxAttempts
	}
	if maxAttempts < 1 {
		return db.Job{}, fmt.Errorf("max_attempts must be greater than zero")
	}

	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return db.Job{}, fmt.Errorf("generate job id: %w", err)
	}

	return db.Job{
		ID:           hex.EncodeToString(id[:]),
		Title:        title,
		Type:         jobType,
		Priority:     priority,
		MaxAttempts:  maxAttempts,
		JobStatus:    status,
		CurrAttempts: 0,
		Payload:      request.Payload,
		CreatedAt:    time.Now().UTC(),
	}, nil
}
