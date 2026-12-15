package wit_test

import (
	"testing"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

func TestSomeAndPointerRoundTrip(t *testing.T) {
	text := "a"
	got := wit.Pointer(wit.Some(&text))
	copied := got != nil && got != &text
	if !copied || *got != "a" {
		t.Fatalf("round trip = %v", got)
	}
	if got := wit.Pointer(wit.Some[string](nil)); got != nil {
		t.Fatalf("nil round trip = %v", got)
	}
}

func TestSomeTextAndTextPointerRoundTrip(t *testing.T) {
	key := "repo:/a"
	if got := wit.TextPointer(wit.SomeText[types.FolderKey](&key)); got == nil || *got != key {
		t.Fatalf("round trip = %v", got)
	}
	if got := wit.TextPointer(cm.None[types.FolderKey]()); got != nil {
		t.Fatalf("none = %v", got)
	}
	if got := wit.SomeText[types.JSON](nil); got.Some() != nil {
		t.Fatalf("nil key = %v", got)
	}
}
