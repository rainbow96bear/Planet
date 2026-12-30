package pkg

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAttempts(t *testing.T) {
	now := time.Now()
	a := NewAttempts(3, time.Minute)
	a.now = func() time.Time { return now }

	for i := range 3 {
		if !a.Take("kim") {
			t.Fatalf("attempt %d was blocked", i+1)
		}
	}
	if a.Take("kim") {
		t.Fatal("4th attempt was allowed")
	}
	if !a.Take("lee") {
		t.Fatal("another key was blocked")
	}

	now = now.Add(time.Minute)
	if !a.Take("kim") {
		t.Fatal("still blocked after the window")
	}

	a.Take("kim")
	a.Take("kim")
	a.Reset("kim")
	if !a.Take("kim") {
		t.Fatal("blocked after reset")
	}
}

func TestAttemptsConcurrent(t *testing.T) {
	a := NewAttempts(5, time.Minute)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if a.Take("kim") {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := allowed.Load(); got != 5 {
		t.Fatalf("allowed = %d, want 5", got)
	}
}
