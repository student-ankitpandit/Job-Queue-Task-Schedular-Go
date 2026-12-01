package queue

import (
	"fmt"

	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
)

type Queue struct {
	queue chan db.Job
	capacity int
	capacityAvailable chan struct{}
}

func NewQueue(cap int) Queue {
	return Queue {
		queue: make(chan db.Job, cap),
		capacity: cap,
		capacityAvailable: make(chan struct{}, 1),
	}
}

func QueueCapacity(q Queue) int {
	return q.capacity
}

func QueueCapacityAvailable(q Queue) <-chan struct{} {
	return q.capacityAvailable
}

func Enqueue(q Queue, job db.Job) error {
	select {
	case q.queue <- job:
		return nil
	default:
		return fmt.Errorf("queue is full, cannot enqueue job with ID: %s", job.ID)
	}
}

func Dequeue(q Queue) (db.Job) {
	job := <- q.queue

	select {
		case q.capacityAvailable <- struct{}{}:
		default:
	}

	return job
}