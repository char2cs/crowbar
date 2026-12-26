package safego_test

import (
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/safego"
)

func TestGo_RecoversPanic(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	safego.Go("test.panic", func() {
		defer wg.Done()
		triggerPanic()
	})
	wg.Wait()
}

func TestGo_RunsNormally(t *testing.T) {
	done := make(chan int, 1)
	safego.Go("test.normal", func() { done <- 42 })
	if got := <-done; got != 42 {
		t.Fatalf("want 42, got %d", got)
	}
}

func triggerPanic() {
	valueAt(nil, 1)
}

func valueAt(
	values []int,
	index int,
) int {
	return values[index]
}
