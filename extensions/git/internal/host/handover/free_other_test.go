//go:build !wasip2

package handover_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
)

func TestFreeLeavesGoMemoryUsable(t *testing.T) {
	held := host("kept")
	handover.Free(data(held))
	if held != "kept" {
		t.Fatalf("held = %q", held)
	}
}
