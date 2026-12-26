package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
)

func TestPathTextIsEmptyWithoutAPath(t *testing.T) {
	path := "/work/app"
	if got := record.PathText(&path); got != path {
		t.Fatalf("PathText = %q, want %q", got, path)
	}
	if got := record.PathText(nil); got != "" {
		t.Fatalf("PathText(nil) = %q, want empty", got)
	}
}
