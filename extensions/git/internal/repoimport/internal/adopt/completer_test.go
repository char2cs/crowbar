package adopt_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

type finishCase struct {
	name    string
	prepare func(w *importworld.World)
	wantErr bool
}

func (tc finishCase) run(t *testing.T) {
	w := importworld.NewWorld()
	tc.prepare(w)
	if _, err := addPath(w, importworld.RepoPath); (err != nil) != tc.wantErr {
		t.Fatalf("err = %v", err)
	}
	want := []string{importworld.Space + " " + importworld.RepoKey}
	if !tc.wantErr && !slices.Equal(w.Revisited, want) {
		t.Fatalf("revisited = %v, want %v", w.Revisited, want)
	}
}

func TestFinisherMarksProtectsAndHandsTheRepoOver(t *testing.T) {
	cases := []finishCase{
		{name: "finishes", prepare: func(w *importworld.World) {}},
		{name: "upsert fails", prepare: func(w *importworld.World) { w.ThreadErr = w.Boom }, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
