package lift_test

import (
	"testing"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/lift"
)

func TestSomeAndPointerRoundTrip(t *testing.T) {
	text := "a"
	if got := lift.Pointer(lift.Some(&text)); got == nil || *got != "a" || got == &text {
		t.Fatalf("round trip = %v", got)
	}
	if got := lift.Pointer(lift.Some[string](nil)); got != nil {
		t.Fatalf("nil round trip = %v", got)
	}
}

func TestSomeTextAndKeyPointerRoundTrip(t *testing.T) {
	key := "repo:/a"
	if got := lift.KeyPointer(lift.SomeText[types.FolderKey](&key)); got == nil || *got != key {
		t.Fatalf("round trip = %v", got)
	}
	if got := lift.KeyPointer(cm.None[types.FolderKey]()); got != nil {
		t.Fatalf("none = %v", got)
	}
	if got := lift.SomeText[types.JSON](nil); got.Some() != nil {
		t.Fatalf("nil key = %v", got)
	}
}
