package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

func TestSomeAndPointerRoundTrip(t *testing.T) {
	text := "a"
	got := handover.Optional(handover.Free, host.Some(&text))
	if got == nil || *got != text {
		t.Fatalf("round trip = %v", got)
	}
	if got := handover.Optional(handover.Free, host.Some[string](nil)); got != nil {
		t.Fatalf("nil round trip = %v", got)
	}
}

func TestSomeTextAndTextPointerRoundTrip(t *testing.T) {
	key := "repo:/a"
	got := handover.Optional(handover.Free, host.SomeText[types.FolderKey](&key))
	if got == nil || *got != key {
		t.Fatalf("round trip = %v", got)
	}
	absent := host.SomeText[types.JSON](nil)
	if !absent.None() {
		t.Fatalf("nil = %v", absent)
	}
}
