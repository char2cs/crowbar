package appdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/appdir"
)

func TestFlowListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"internal/app/flow/newthread",
		"internal/app/flow/toolset/internal/endpoint",
	} {
		if !slices.Contains(appdir.Flow(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
