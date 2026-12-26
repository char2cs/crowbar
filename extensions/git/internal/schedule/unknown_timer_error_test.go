package schedule_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestUnknownTimerErrorNamesTheTimer(t *testing.T) {
	if got := (schedule.UnknownTimerError{ID: "nightly"}).Error(); !strings.HasSuffix(got, "nightly") {
		t.Fatalf("error = %q", got)
	}
}
