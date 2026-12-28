package codec_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

const mostPerFile = 12

type listedShape struct {
	Start int `json:"start"`
}

type listedFile struct {
	Path   string        `json:"path"`
	Shapes []listedShape `json:"shapes"`
	Mode   string        `json:"mode,omitempty"`
}

func allocationsFor(
	t *testing.T,
	count int,
) float64 {
	t.Helper()
	files := slices.Repeat([]listedFile{{Path: "a.txt", Shapes: []listedShape{{Start: 1}}}}, count)
	return testing.AllocsPerRun(5, func() {
		_, err := codec.EncodeJSON(files)
		requireNone(t, err)
	})
}

func requireNone(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestTheFieldsOfATypeAreReadOnceForAWholeList(t *testing.T) {
	grown := (allocationsFor(t, 2000) - allocationsFor(t, 1000)) / 1000
	if grown > mostPerFile {
		t.Fatalf("each file of a list costs %.1f allocations, want at most %d", grown, mostPerFile)
	}
}
