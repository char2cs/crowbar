package programdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/programdir"
)

func TestToolListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"tests",
		"wit/crowbar-extension@1",
	} {
		if !slices.Contains(programdir.Tool(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
