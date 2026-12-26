package where_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

func TestFolderResultCodec(t *testing.T) {
	result, err := where.FolderResult("wt-1")
	if err != nil {
		t.Fatalf("folder result: %v", err)
	}
	assertion.RequireEqual(t, result.Value, `{"folder":"wt-1"}`)
}
