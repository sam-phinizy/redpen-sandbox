package cache

import (
	"testing"
	"time"
)

func TestLRUCacheBasic(t *testing.T) {
	c := NewLRUCache(2, time.Minute)
	c.Set("a", []byte("1"))
	c.Set("b", []byte("2"))

	got, ok := c.Get("a")
	if !ok || string(got) != "1" {
		t.Fatalf("expected 1, got %q (ok=%v)", got, ok)
	}
}
