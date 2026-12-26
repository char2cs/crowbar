package appdir_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule/internal/appdir"
)

func TestAdapterListsItsArea(t *testing.T) {
	for _, dir := range []string{
		"internal/adapter",
		"internal/app/flowset/internal/provisioning",
	} {
		if !slices.Contains(appdir.Adapter(), dir) {
			t.Errorf("%s is not listed", dir)
		}
	}
}
