package value_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
)

func TestEmptyValuesAreAccepted(t *testing.T) {
	w := rootfix.NewWorld()
	_, err := rootfix.Invoke(t, w, "git.merge", invocation.Call{FolderKey: rootfix.CKey}, "")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
}
