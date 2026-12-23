package appdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/appdir"
)

func TestModelListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"internal/app/model/actionview",
		"internal/app/model/threadmapper",
	} {
		if !slices.Contains(appdir.Model(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
