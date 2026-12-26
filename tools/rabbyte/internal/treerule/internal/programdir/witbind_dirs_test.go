package programdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/programdir"
)

func TestWitbindListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"tools/witbind/internal/gen",
		"tools/witbind/internal/wit/resolve",
	} {
		if !slices.Contains(programdir.Witbind(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
