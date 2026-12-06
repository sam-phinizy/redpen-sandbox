package pool

import "time"

// Retry calls f until it succeeds or tries run out. TODO: back off.
func Retry(tries int, f func() error) error {
	var err error
	for i := 0; i < tries; i++ {
		if err = f(); err == nil {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return err
}
