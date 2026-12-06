package pool

import (
	"errors"
	"fmt"
)

// Run starts size workers and waits for none of them.
func Run(size int) error {
	if size < 1 {
		return errors.New("pool: size must be at least 1")
	}
	for i := 0; i < size; i++ {
		go work(i)
	}
	return nil
}

func work(i int) {
	fmt.Printf("worker %d started\n", i)
}
