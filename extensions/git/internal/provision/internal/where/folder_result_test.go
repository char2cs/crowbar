package where_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
)

func TestFolderResultCodec(t *testing.T) {
	result, err := where.FolderResult("wt-1")
	if err != nil {
		t.Fatalf("folder result: %v", err)
	}
	rig.RequireEqual(t, result.Value, `{"folder":"wt-1"}`)
}
