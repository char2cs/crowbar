package wit_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/guest/handover"

	"github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/guest/wit"
)

func TestSomeAndPointerRoundTrip(t *testing.T) {
	text := "a"
	got := handover.Optional(handover.Free, wit.Some(&text))
	if got == nil || *got != text {
		t.Fatalf("round trip = %v", got)
	}
	if got := handover.Optional(handover.Free, wit.Some[string](nil)); got != nil {
		t.Fatalf("nil round trip = %v", got)
	}
}

func TestSomeTextAndTextPointerRoundTrip(t *testing.T) {
	key := "repo:/a"
	got := handover.Optional(handover.Free, wit.SomeText[types.FolderKey](&key))
	if got == nil || *got != key {
		t.Fatalf("round trip = %v", got)
	}
	absent := wit.SomeText[types.JSON](nil)
	if !absent.None() {
		t.Fatalf("nil = %v", absent)
	}
}
