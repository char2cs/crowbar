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

func TestRecoverFn_InvokesOnPanic(t *testing.T) {
	var got any
	func() {
		defer safego.RecoverFn("test.recoverfn", func(r any) { got = r })
		triggerPanic()
	}()
	if _, isErr := got.(error); !isErr {
		t.Fatalf("onPanic not invoked with the recovered value; got %v", got)
	}
}

func TestRecover_NoPanic_NoOp(t *testing.T) {
	ran := false
	func() {
		defer safego.Recover("test.clean")
		ran = true
	}()
	if !ran {
		t.Fatal("body did not run")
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
