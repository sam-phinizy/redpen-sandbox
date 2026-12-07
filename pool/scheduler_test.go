package pool

import (
	"context"
	"testing"
	"time"
)

func TestSchedulerHappyPath(t *testing.T) {
	s := NewScheduler(2, 8)
	s.Start(context.Background())
	time.Sleep(10 * time.Millisecond)

	err := s.Submit(Job{
		ID:      "job-1",
		Payload: []byte("hello"),
		Handler: func(_ context.Context, p []byte) ([]byte, error) {
			return append(p, '!'), nil
		},
	})
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}

	res := <-s.Results()
	if res.JobID != "job-1" || string(res.Output) != "hello!" {
		t.Fatalf("unexpected result: %+v", res)
	}
	s.Close()
}
