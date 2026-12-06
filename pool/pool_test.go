package pool

import "testing"

func TestRunStartsWorkers(t *testing.T) {
	if err := Start(2); err != nil {
		t.Fatal(err)
	}
}
