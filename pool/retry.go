package pool

import (
	"context"
	"math/rand"
	"time"
)

// Retry calls f until it succeeds or tries run out, using exponential backoff with jitter.
func Retry(tries int, f func() error) error {
	return RetryWithContext(context.Background(), tries, 10*time.Millisecond, f)
}

// RetryWithContext retries f up to tries times with exponential backoff starting at base.
func RetryWithContext(ctx context.Context, tries int, base time.Duration, f func() error) error {
	var err error
	for i := 0; i < tries; i++ {
		if err = f(); err == nil {
			return nil
		}
		delay := base << i
		jitter := time.Duration(rand.Int63n(int64(delay/2) + 1))
		time.Sleep(delay + jitter)
	}
	return err
}
