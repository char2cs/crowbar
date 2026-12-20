package world_test

import (
	"io/fs"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fake/world"
)

type readCase struct {
	name    string
	files   map[string]string
	target  string
	want    string
	wantErr error
}

func (tc readCase) run(t *testing.T) {
	w := world.New()
	w.Files = tc.files
	content, err := w.ReadFile(tc.target)
	if err != tc.wantErr || string(content) != tc.want {
		t.Fatalf("ReadFile = %q, %v", content, err)
	}
}

func TestReadFileServesTheSeededFiles(t *testing.T) {
	cases := []readCase{
		{name: "present", files: map[string]string{"/a": "x"}, target: "/a", want: "x"},
		{name: "absent", target: "/a", wantErr: fs.ErrNotExist},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCheckoutsAndLinesAreFixtures(t *testing.T) {
	if world.Repo().Key == world.Tree().Key || world.ManyLines(3) != "pattern-0\npattern-1\npattern-2" {
		t.Fatal("fixtures changed")
	}
	world.RequireNoError(t, nil)
}
