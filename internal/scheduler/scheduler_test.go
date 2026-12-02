package scheduler

import (
	"testing"
	"time"

	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
	"github.com/student-ankitpandit/job-queue-task-schedular/internal/queue"
)

func TestScheduleQueueJobAddsJobAndNotifies(t *testing.T) {
	s := NewScheduler()
	job := db.Job{ID: "job-1", Priority: db.HighPriority}

	if err := s.ScheduleQueueJob(job); err != nil {
		t.Fatal(err)
	}
	if got := len(*s.WaitingJobs); got != 1 {
		t.Fatalf("expected one waiting job, got %d", got)
	}
	if got := (*s.WaitingJobs)[0].ID; got != job.ID {
		t.Fatalf("expected waiting job %q, got %q", job.ID, got)
	}
	select {
	case <-s.wake:
	default:
		t.Fatal("expected scheduling notification")
	}
}

func TestScheduleTimedJobAddsOneTimedJob(t *testing.T) {
	s := NewScheduler()
	job := db.Job{ID: "timed-1"}
	target := time.Now().Add(time.Hour)

	if err := s.ScheduleTimedJob(job, target); err != nil {
		t.Fatal(err)
	}
	if got := len(*s.TimedJobs); got != 1 {
		t.Fatalf("expected one timed job, got %d", got)
	}

	now := time.Now()
	want := target
	allowedStart := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location())
	if target.Before(allowedStart) {
		want = allowedStart
	}
	got := (*s.TimedJobs)[0]
	if got.Job.ID != job.ID {
		t.Fatalf("expected timed job %q, got %q", job.ID, got.Job.ID)
	}
	if !got.ScheduledAt.Equal(want) {
		t.Fatalf("expected scheduled time %s, got %s", want, got.ScheduledAt)
	}
}

func TestRunDispatchesHigherPriorityJobFirst(t *testing.T) {
	s := NewScheduler()
	defer s.Stop()
	jobQueue := queue.NewQueue(2)

	lowPriority := db.Job{ID: "low", Priority: db.LowPriority}
	highPriority := db.Job{ID: "high", Priority: db.HighPriority}
	if err := s.ScheduleQueueJob(lowPriority); err != nil {
		t.Fatal(err)
	}
	if err := s.ScheduleQueueJob(highPriority); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		s.Run(jobQueue)
		close(done)
	}()

	if got := dequeueWithin(t, jobQueue); got.ID != highPriority.ID {
		t.Fatalf("expected high-priority job first, got %q", got.ID)
	}
	if got := dequeueWithin(t, jobQueue); got.ID != lowPriority.ID {
		t.Fatalf("expected low-priority job second, got %q", got.ID)
	}

	s.Stop()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not stop")
	}
}

func dequeueWithin(t *testing.T, jobQueue queue.Queue) db.Job {
	t.Helper()
	result := make(chan db.Job, 1)
	go func() {
		result <- queue.Dequeue(jobQueue)
	}()

	select {
	case job := <-result:
		return job
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for scheduled job")
		return db.Job{}
	}
}
