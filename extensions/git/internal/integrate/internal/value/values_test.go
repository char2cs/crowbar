package value_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
)

func TestEmptyValuesAreAccepted(t *testing.T) {
	w := fake.NewWorld()
	_, err := fake.Invoke(t, w, "git.merge", invocation.Call{FolderKey: fake.CKey}, "")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
}
