package rig_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

type spaceCase struct {
	name    string
	spaces  bool
	wantErr bool
}

func (tc spaceCase) run(t *testing.T) {
	w := rig.NewWorld()
	if !tc.spaces {
		w.Spaces = nil
	}
	_, err := w.Add(rig.RepoPath)
	if (err != nil) != tc.wantErr {
		t.Fatalf("err = %v", err)
	}
}

func TestSpaceViewComesFromTheWorldsSpaces(t *testing.T) {
	cases := []spaceCase{
		{name: "known space", spaces: true},
		{name: "no spaces", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
