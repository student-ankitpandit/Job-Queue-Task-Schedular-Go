package worker

import (
	"fmt"

	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/dlq"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/executor"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/queue"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/scheduler"
)

type Worker struct {
	jobQueue queue.Queue
	executor *executor.Executor
	scheduler *scheduler.Scheduler
	dlq *dlq.DeadLetterQueue
}

func NewWorker(jobQueue queue.Queue, executor *executor.Executor, scheduler *scheduler.Scheduler, dlq *dlq.DeadLetterQueue) *Worker {
	return &Worker{
		jobQueue: jobQueue,
		executor: executor,
		scheduler: scheduler,
		dlq: dlq,
	}
}

func (w *Worker) Start() {
	for {
		job	:= queue.Dequeue(w.jobQueue)
		job.JobStatus = db.StatusInProgress
		job.CurrAttempts++
		err := w.executor.Execute(job)

		if err == nil {
			job.JobStatus = db.StatusCompleted
			continue
		}

		if job.CurrAttempts < job.MaxAttempts {
			job.JobStatus = db.StatusPending
			if scheduleErr := w.scheduler.ScheduleQueueJob(job); scheduleErr != nil {
				job.JobStatus = db.StatusFailed
				w.dlq.AddEntry(job, 
					fmt.Errorf("execution failed: %v, can't retry scheduling: %w", 
					err, 
					scheduleErr,
				))
				continue
			}
			continue
		}

		job.JobStatus = db.StatusFailed
		w.dlq.AddEntry(job, err)
	}
}