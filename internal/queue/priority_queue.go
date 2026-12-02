package queue

import (
	"time"

	"github.com/student-ankitpandit/job-queue-task-schedular/internal/db"
)

var priorityMp = map[string]int{
	"high":   3,
	"medium": 2,
	"low":    1,
}

type TimedJob struct {
	Job         db.Job
	ScheduledAt time.Time
}

type JobPriorityQueue []*db.Job

func (pq JobPriorityQueue) Len() int {
	return len(pq)
}

func (pq JobPriorityQueue) Less(i, j int) bool {
	return priorityMp[string(pq[i].Priority)] > priorityMp[string(pq[j].Priority)]
}

func (pq JobPriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *JobPriorityQueue) Push(x any) {
	job := x.(*db.Job) //type assertion
	*pq = append(*pq, job)
}

func (pq *JobPriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	x := old[n-1]
	*pq = old[0 : n-1]
	return x
}

type TimePriorityQueue []*TimedJob

func (pq TimePriorityQueue) Len() int {
	return len(pq)
}

func (pq TimePriorityQueue) Less(i, j int) bool {
	return pq[i].ScheduledAt.Before(pq[j].ScheduledAt)
}

func (pq TimePriorityQueue) Peek() *TimedJob {
	if len(pq) == 0 {
		return nil
	}
	return pq[0]
}

func (pq TimePriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *TimePriorityQueue) Push(x any) {
	timedJob := x.(*TimedJob)
	*pq = append(*pq, timedJob)
}

func (pq *TimePriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	x := old[n-1]
	*pq = old[0 : n-1]
	return x
}
