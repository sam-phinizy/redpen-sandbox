package pool

import "testing"

func TestRunStartsWorkers(t *testing.T) {
	if err := Run(2); err != nil {
		t.Fatal(err)
	}
}
