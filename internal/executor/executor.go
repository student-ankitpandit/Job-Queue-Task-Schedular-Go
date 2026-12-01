package executor

import (
	"encoding/json"
	"fmt"

	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
)

type Handler func(json.RawMessage) error

type Executor struct {
	handlers map[string]Handler
}

func NewExecutor() *Executor {
	return &Executor{
		handlers: make(map[string]Handler),
	}
}

func (e *Executor) RegisterExecutor(jobType string, handler Handler) error {
	if jobType == "" {
		return fmt.Errorf("job type cannot be empty")
	}

	if handler == nil {
		return fmt.Errorf("executor handler cannot be nil")
	}

	e.handlers[jobType] = handler
	return nil
}

func (e *Executor) Execute(job db.Job) error {
	handler, exists := e.handlers[job.Type]
	if !exists {
		return fmt.Errorf("no handler registered for job type: %s", job.Type)
	}

	return handler(job.Payload)
}