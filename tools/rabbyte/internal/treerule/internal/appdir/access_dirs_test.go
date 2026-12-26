package appdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/appdir"
)

func TestAccessListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"internal/app/access/file",
		"internal/app/access/terminal/theme",
	} {
		if !slices.Contains(appdir.Access(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
