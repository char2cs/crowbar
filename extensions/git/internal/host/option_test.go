package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

func TestSomeCarriesAValueOrNothing(t *testing.T) {
	text := "a"
	held := host.Some(&text)
	if got := held.Some(); got == nil || *got != "a" {
		t.Fatalf("some = %v", got)
	}
	if got := host.Some[string](nil); !got.None() {
		t.Fatalf("nil = %v", got)
	}
}

func TestSomeTextConvertsTheText(t *testing.T) {
	key := "repo:/a"
	keyed := host.SomeText[types.FolderKey](&key)
	if got := keyed.Some(); got == nil || string(*got) != key {
		t.Fatalf("some = %v", got)
	}
	if got := host.SomeText[types.JSON](nil); !got.None() {
		t.Fatalf("nil = %v", got)
	}
}
