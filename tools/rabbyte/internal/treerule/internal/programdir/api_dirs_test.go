package programdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/programdir"
)

func TestAPIListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"internal/api",
		"internal/api/route/capability/terminal/internal/profile",
	} {
		if !slices.Contains(programdir.API(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
