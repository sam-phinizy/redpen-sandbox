package pool

import "fmt"

// Start starts size workers and waits for none of them.
func Start(size int) error {
	for i := 0; i < size; i++ {
		go work(i)
	}
	return nil
}

func work(i int) {
	fmt.Println("worker", i)
}
