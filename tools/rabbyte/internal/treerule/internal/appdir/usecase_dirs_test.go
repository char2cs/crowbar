package appdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/appdir"
)

func TestUsecaseListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"internal/app/usecase/space",
		"internal/app/usecase/thread/upload",
	} {
		if !slices.Contains(appdir.Usecase(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
