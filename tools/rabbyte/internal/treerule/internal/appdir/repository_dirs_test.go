package appdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/appdir"
)

func TestRepositoryListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"internal/app/repository/space",
		"internal/app/repository/operation/internal/command/tx",
	} {
		if !slices.Contains(appdir.Repository(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
