package producer

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/scheduler"
)

func TestNewJobAcceptsCreateRequestExample(t *testing.T) {
	var request db.JobCreation
	err := json.Unmarshal([]byte(`{
		"title": "Print a message",
		"job_type": "PRINT",
		"job_status": "PENDING",
		"priority": "HIGH",
		"payload": {"message": "Hello from the job queue"}
	}`), &request)
	if err != nil {
		t.Fatal(err)
	}

	job, err := newJob(request)
	if err != nil {
		t.Fatal(err)
	}
	if job.ID == "" {
		t.Fatal("expected generated job ID")
	}
	if job.Type != "PRINT" || job.Priority != db.HighPriority {
		t.Fatalf("unexpected job type or priority: %q, %q", job.Type, job.Priority)
	}
	if job.JobStatus != db.StatusPending || job.MaxAttempts != defaultMaxAttempts {
		t.Fatalf("unexpected initial status or retry limit: %q, %d", job.JobStatus, job.MaxAttempts)
	}
	if string(job.Payload) != `{"message": "Hello from the job queue"}` {
		t.Fatalf("unexpected payload: %s", job.Payload)
	}
}

func TestNewJobRejectsInvalidCreation(t *testing.T) {
	tests := []struct {
		name    string
		request db.JobCreation
	}{
		{
			name: "missing title",
			request: db.JobCreation{
				Type:     "PRINT",
				Priority: db.HighPriority,
				Payload:  json.RawMessage(`{"message":"hello"}`),
			},
		},
		{
			name: "invalid priority",
			request: db.JobCreation{
				Title:    "Print a message",
				Type:     "PRINT",
				Priority: "urgent",
				Payload:  json.RawMessage(`{"message":"hello"}`),
			},
		},
		{
			name: "non-pending initial status",
			request: db.JobCreation{
				Title:     "Print a message",
				Type:      "PRINT",
				Priority:  db.HighPriority,
				JobStatus: db.StatusCompleted,
				Payload:   json.RawMessage(`{"message":"hello"}`),
			},
		},
		{
			name: "non-object payload",
			request: db.JobCreation{
				Title:    "Print a message",
				Type:     "PRINT",
				Priority: db.HighPriority,
				Payload:  json.RawMessage(`"hello"`),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := newJob(test.request); err == nil {
				t.Fatal("expected invalid job request to fail")
			}
		})
	}
}

func TestProduceJobsPersistsAndSchedulesJob(t *testing.T) {
	database, store := newProducerTestDB(t, nil)
	jobScheduler := scheduler.NewScheduler()
	router := gin.New()
	router.POST("/jobs", ProduceJobs(database, jobScheduler))

	response := postJob(router, validCreateJobRequest)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, response.Code, response.Body)
	}

	var job db.Job
	if err := json.Unmarshal(response.Body.Bytes(), &job); err != nil {
		t.Fatal(err)
	}
	if job.ID == "" || job.Type != "PRINT" || job.JobStatus != db.StatusPending {
		t.Fatalf("unexpected response job: %+v", job)
	}
	if got := len(*jobScheduler.WaitingJobs); got != 1 {
		t.Fatalf("expected one scheduled job, got %d", got)
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	if store.execCount != 1 || !strings.Contains(store.query, "INSERT INTO jobs") {
		t.Fatalf("expected one jobs insert, got %d executions of %q", store.execCount, store.query)
	}
}

func TestProduceJobsRejectsInvalidRequestWithoutDatabaseWrite(t *testing.T) {
	database, store := newProducerTestDB(t, nil)
	jobScheduler := scheduler.NewScheduler()
	router := gin.New()
	router.POST("/jobs", ProduceJobs(database, jobScheduler))

	response := postJob(router, `{"job_type":"PRINT","priority":"HIGH","payload":{"message":"hello"}}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	if store.execCount != 0 {
		t.Fatalf("expected no database writes, got %d", store.execCount)
	}
	if got := len(*jobScheduler.WaitingJobs); got != 0 {
		t.Fatalf("expected no scheduled jobs, got %d", got)
	}
}

func TestProduceJobsReturnsDatabaseErrorWithoutScheduling(t *testing.T) {
	database, store := newProducerTestDB(t, errors.New("database unavailable"))
	jobScheduler := scheduler.NewScheduler()
	router := gin.New()
	router.POST("/jobs", ProduceJobs(database, jobScheduler))

	response := postJob(router, validCreateJobRequest)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, response.Code)
	}
	if !strings.Contains(response.Body.String(), "database unavailable") {
		t.Fatalf("expected database error in response, got %s", response.Body)
	}
	if got := len(*jobScheduler.WaitingJobs); got != 0 {
		t.Fatalf("expected no scheduled jobs after database error, got %d", got)
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	if store.execCount != 1 {
		t.Fatalf("expected one attempted database write, got %d", store.execCount)
	}
}

const validCreateJobRequest = `{
	"title": "Print a message",
	"job_type": "PRINT",
	"job_status": "PENDING",
	"priority": "HIGH",
	"payload": {"message": "Hello from the job queue"}
}`

func postJob(router http.Handler, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

type producerTestStore struct {
	mu        sync.Mutex
	execErr   error
	execCount int
	query     string
}

type producerTestConnector struct {
	store *producerTestStore
}

func (connector *producerTestConnector) Connect(context.Context) (driver.Conn, error) {
	return &producerTestConn{store: connector.store}, nil
}

func (connector *producerTestConnector) Driver() driver.Driver {
	return connector
}

func (connector *producerTestConnector) Open(string) (driver.Conn, error) {
	return &producerTestConn{store: connector.store}, nil
}

type producerTestConn struct {
	store *producerTestStore
}

func (conn *producerTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("Prepare is not supported")
}

func (*producerTestConn) Close() error {
	return nil
}

func (*producerTestConn) Begin() (driver.Tx, error) {
	return nil, errors.New("transactions are not supported")
}

func (conn *producerTestConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	conn.store.mu.Lock()
	defer conn.store.mu.Unlock()
	conn.store.execCount++
	conn.store.query = query
	if conn.store.execErr != nil {
		return nil, conn.store.execErr
	}
	return driver.RowsAffected(1), nil
}

func newProducerTestDB(t *testing.T, execErr error) (*sql.DB, *producerTestStore) {
	t.Helper()
	store := &producerTestStore{execErr: execErr}
	database := sql.OpenDB(&producerTestConnector{store: store})
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	return database, store
}
