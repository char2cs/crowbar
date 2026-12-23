package programdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/programdir"
)

func TestCommandListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"cmd/crowbar/client",
		"cmd/crowbar/serve/internal/hook/internal/proxy",
	} {
		if !slices.Contains(programdir.Command(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
