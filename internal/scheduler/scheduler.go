package scheduler

import (
	"container/heap"
	"sync"
	"time"

	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/queue"
)

type Scheduler struct {
	TimedJobs   *queue.TimePriorityQueue
	WaitingJobs *queue.JobPriorityQueue
	mu          sync.Mutex
	wake        chan struct{}
	stop        chan struct{}
	stopOnce    sync.Once
}

func NewScheduler() *Scheduler {
	s := &Scheduler{
		TimedJobs:   &queue.TimePriorityQueue{},
		WaitingJobs: &queue.JobPriorityQueue{},
		wake:        make(chan struct{}, 1),
		stop:        make(chan struct{}),
	}
	return s
}

func (s *Scheduler) ScheduleQueueJob(job db.Job) error {
	s.mu.Lock()
	heap.Push(s.WaitingJobs, &job)
	s.mu.Unlock()

	s.Notify()
	return nil
}

func (s *Scheduler) ScheduleTimedJob(job db.Job, t time.Time) error {
	s.mu.Lock()
	heap.Push(s.TimedJobs, &job)
	s.mu.Unlock()

	var scheduledAt time.Time
	now := time.Now()

	allowedStart := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location())
	if(t.Before(allowedStart)) {
		scheduledAt = allowedStart
	} else {
		scheduledAt = t
	}

	timedJob := queue.TimedJob{
		Job:         job,
		ScheduledAt: scheduledAt,
	}

	s.mu.Lock()
	heap.Push(s.TimedJobs, &timedJob)
	s.mu.Unlock()

	s.Notify()

	return nil
}		

func (s *Scheduler) Run (jobQueue queue.Queue) {
	for {
		now := time.Now()
		s.mu.Lock()
		for s.TimedJobs.Len() > 0 && !s.TimedJobs.Peek().ScheduledAt.After(now) {
			timedJob := heap.Pop(s.TimedJobs).(*queue.TimedJob)
			heap.Push(s.WaitingJobs, &timedJob.Job)
		}
		s.mu.Unlock()

		for{
			s.mu.Lock()
			if s.WaitingJobs.Len() == 0 {
				s.mu.Unlock()
				break
			}
			job := *heap.Pop(s.WaitingJobs).(*db.Job)
			s.mu.Unlock()

			if err := queue.Enqueue(jobQueue, job); err != nil {
				s.mu.Lock()
				heap.Push(s.WaitingJobs, &job)
				s.mu.Unlock()
				break
			}
		}

		var timer *time.Timer
		var timerC <-chan time.Time
		s.mu.Lock()
		if s.TimedJobs.Len() > 0 {
			delay := time.Until(s.TimedJobs.Peek().ScheduledAt)
			if delay < 0 {
				delay = 0
			}
			timer = time.NewTimer(delay)
			timerC = timer.C
		}
		s.mu.Unlock()

		select {
		case <-queue.QueueCapacityAvailable(jobQueue):
		case <-s.wake:
		case <-timerC:
		case <-s.stop:
			if timer != nil {
				timer.Stop()
			}
			return
		}

		if timer != nil && !timer.Stop() {
			select {
			case <-timer.C: 
			default:
			}
		}
	}
}

func (s *Scheduler) Stop() {
	s.stopOnce.Do(func() {
		close(s.stop)
	})
}

func (s *Scheduler) Notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}