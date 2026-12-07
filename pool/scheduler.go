package pool

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Job represents a unit of work executed by the Scheduler.
type Job struct {
	ID      string
	Payload []byte
	Handler func(context.Context, []byte) ([]byte, error)
}

// Result captures the outcome of a single Job execution.
type Result struct {
	JobID      string
	Output     []byte
	Err        error
	Duration   time.Duration
	FinishedAt time.Time
}

// Scheduler fans jobs out to a fixed pool of workers and publishes results.
type Scheduler struct {
	mu      sync.Mutex
	wg      sync.WaitGroup
	workers int
	jobs    chan Job
	results chan Result
	closed  bool
	stats   map[string]int
}

// NewScheduler creates a scheduler with the given worker count and queue capacity.
func NewScheduler(workers, queueSize int) *Scheduler {
	if workers < 1 {
		workers = 1
	}
	if queueSize < 1 {
		queueSize = 16
	}
	return &Scheduler{
		workers: workers,
		jobs:    make(chan Job, queueSize),
		results: make(chan Result, queueSize),
		stats:   make(map[string]int),
	}
}

// Start launches the worker goroutines.
func (s *Scheduler) Start(ctx context.Context) {
	for i := 0; i < s.workers; i++ {
		go func(workerID int) {
			s.wg.Add(1)
			defer s.wg.Done()
			for job := range s.jobs {
				started := time.Now()
				out, err := job.Handler(ctx, job.Payload)
				res := Result{
					JobID:      job.ID,
					Output:     out,
					Err:        err,
					Duration:   time.Since(started),
					FinishedAt: time.Now(),
				}
				if err != nil {
					s.stats["failed"]++
				} else {
					s.stats["succeeded"]++
				}
				s.results <- res
			}
		}(i)
	}
}

// Submit enqueues a job, returning an error if the scheduler is closed.
func (s *Scheduler) Submit(job Job) error {
	if s.closed {
		return errors.New("scheduler: closed")
	}
	s.jobs <- job
	return nil
}

// SubmitWithTimeout attempts to enqueue a job before the timeout expires.
func (s *Scheduler) SubmitWithTimeout(job Job, timeout time.Duration) error {
	if s.closed {
		return errors.New("scheduler: closed")
	}
	done := make(chan struct{})
	go func() {
		s.jobs <- job
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-time.After(timeout):
		return errors.New("scheduler: submit timed out")
	}
}

// Results returns the channel of completed job results.
func (s *Scheduler) Results() <-chan Result {
	return s.results
}

// Stats returns a snapshot of succeeded and failed counts.
func (s *Scheduler) Stats() map[string]int {
	return s.stats
}

// Close stops accepting new jobs and waits for in-flight work to finish.
func (s *Scheduler) Close() {
	if s.closed {
		return
	}
	s.closed = true
	close(s.jobs)
	s.wg.Wait()
	close(s.results)
}
