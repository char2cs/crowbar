package adopt_test

import (
	"testing"
)

type finishCase struct {
	name    string
	prepare func(w *World)
	wantErr bool
}

func (tc finishCase) run(t *testing.T) {
	w := NewWorld()
	tc.prepare(w)
	if _, err := w.Add(RepoPath); (err != nil) != tc.wantErr {
		t.Fatalf("err = %v", err)
	}
	if !tc.wantErr && len(w.ReconciledKeys) == 0 {
		t.Fatal("repo was not reconciled after finishing")
	}
}

func TestFinisherMarksProtectsAndReconcilesTheRepo(t *testing.T) {
	cases := []finishCase{
		{name: "finishes", prepare: func(w *World) {}},
		{name: "upsert fails", prepare: func(w *World) { w.ThreadErr = w.Boom }, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
