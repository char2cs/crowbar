package schedule_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestDirtyTreeErrorNamesTheCheckout(t *testing.T) {
	if got := (schedule.DirtyTreeError{Cwd: "/wt/a"}).Error(); !strings.HasSuffix(got, "/wt/a") {
		t.Fatalf("error = %q", got)
	}
}
