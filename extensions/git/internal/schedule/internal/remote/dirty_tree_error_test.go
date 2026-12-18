package remote_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/remote"
)

func TestDirtyTreeErrorNamesTheCheckout(t *testing.T) {
	if got := (remote.DirtyTreeError{Cwd: "/wt/a"}).Error(); !strings.HasSuffix(got, "/wt/a") {
		t.Fatalf("error = %q", got)
	}
}
