package host_test

import (
	"testing"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

func TestSomeAndPointerRoundTrip(t *testing.T) {
	text := "a"
	got := host.Pointer(host.Some(&text))
	copied := got != nil && got != &text
	if !copied || *got != "a" {
		t.Fatalf("round trip = %v", got)
	}
	if got := host.Pointer(host.Some[string](nil)); got != nil {
		t.Fatalf("nil round trip = %v", got)
	}
}

func TestSomeTextAndTextPointerRoundTrip(t *testing.T) {
	key := "repo:/a"
	if got := host.TextPointer(host.SomeText[types.FolderKey](&key)); got == nil || *got != key {
		t.Fatalf("round trip = %v", got)
	}
	if got := host.TextPointer(cm.None[types.FolderKey]()); got != nil {
		t.Fatalf("none = %v", got)
	}
	if got := host.SomeText[types.JSON](nil); got.Some() != nil {
		t.Fatalf("nil key = %v", got)
	}
}
