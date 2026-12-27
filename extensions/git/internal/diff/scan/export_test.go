package scan

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
)

const wholeDiff = 1 << 20

func FilesOf(
	t testing.TB,
	text string,
) []ChangedFile {
	t.Helper()
	page := PageOf(t, wholeDiff, text)
	if page.Next != nil {
		t.Fatalf("the page stopped at %+v", page.Next)
	}
	return page.Files
}

func PageOf(
	t testing.TB,
	limit int,
	text string,
) Page {
	t.Helper()
	reading := NewPage(limit)
	for rest := text; rest != ""; {
		size := min(7, len(rest))
		_, err := reading.Write([]byte(rest[:size]))
		if errors.Is(err, output.ErrEnough) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		rest = rest[size:]
	}
	return reading.Page()
}
