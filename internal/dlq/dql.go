package dlq

import (
	"sync"
	"time"

	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
)

type Entry struct {
	job db.Job
	Reason string
	FailedAt time.Time
}

type DeadLetterQueue struct {
	Entries []Entry
	mu sync.Mutex
}

func NewDeadLetterQueue() *DeadLetterQueue {
	return &DeadLetterQueue{
		Entries: make([]Entry, 0),
	}
}

func (dlq *DeadLetterQueue) AddEntry(job db.Job, err error) {
	dlq.mu.Lock()
	defer dlq.mu.Unlock()

	dlq.Entries = append(dlq.Entries, Entry{
		job: job,
		Reason: err.Error(),
		FailedAt: time.Now(),
	})
}

func (dlq *DeadLetterQueue) GetEntries() []Entry {
	dlq.mu.Lock()
	defer dlq.mu.Unlock()	

	return append([]Entry(nil), dlq.Entries...)
}