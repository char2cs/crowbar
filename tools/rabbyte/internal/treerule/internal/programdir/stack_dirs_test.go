package programdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/programdir"
)

func TestStackListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"internal/internal/agent",
		"internal/option",
	} {
		if !slices.Contains(programdir.Stack(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
