package safego_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/safego"
)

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
