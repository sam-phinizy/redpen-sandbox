package pool

import "fmt"

// Run starts size workers and waits for none of them.
func Run(size int) error {
	for i := 0; i < size; i++ {
		go work(i)
	}
	return nil
}

func work(i int) {
	fmt.Printf("worker %d started\n", i)
}
