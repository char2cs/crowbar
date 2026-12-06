package folderpath_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderpath"
)

type escapesCase struct {
	name      string
	folder    string
	base      string
	reference string
	want      bool
}

func assertEscapes(
	t *testing.T,
	test escapesCase,
) {
	t.Helper()
	if got := folderpath.Escapes(test.folder, test.base, test.reference); got != test.want {
		t.Errorf("got %v want %v", got, test.want)
	}
}

func TestEscapes(t *testing.T) {
	tests := []escapesCase{
		{name: "same directory", folder: "/r/app", base: "/r/app/src", reference: "./a"},
		{name: "up inside the folder", folder: "/r/app", base: "/r/app/panes/src", reference: "../../lib/a"},
		{name: "up to the folder root", folder: "/r/app", base: "/r/app/src", reference: ".."},
		{name: "into a sibling folder", folder: "/r/app", base: "/r/app/src", reference: "../../api/a", want: true},
		{name: "above the repository", folder: "/r/app", base: "/r/app", reference: "../../../x", want: true},
		{name: "folder itself is the parent", folder: "/r/app", base: "/r/app", reference: "..", want: true},
		{name: "absolute inside", folder: "/r/app", base: "/r/app/src", reference: "/r/app/x"},
		{name: "absolute outside", folder: "/r/app", base: "/r/app/src", reference: "/r/api/x", want: true},
		{name: "prefix of a longer name", folder: "/r/app", base: "/r/app", reference: "../app2/x", want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertEscapes(t, test)
		})
	}
}
