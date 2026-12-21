package rig_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

type addCase struct {
	name     string
	path     string
	wantKeys []string
}

func (tc addCase) run(t *testing.T) {
	w := rig.NewWorld()
	w.Tops[tc.path] = tc.path
	if _, err := w.Add(tc.path); err != nil {
		t.Fatal(err)
	}
	keys := w.Keys()
	failed := len(keys) != len(tc.wantKeys) || (len(keys) > 0 && keys[0] != tc.wantKeys[0])
	if failed {
		t.Fatalf("keys = %v, want %v", keys, tc.wantKeys)
	}
	unwired := w.Service() == nil || w.Renamer() == nil || w.IconChanger() == nil
	if unwired {
		t.Fatal("world services not wired")
	}
}

func TestWorldAddsAReposFolderInTheSpace(t *testing.T) {
	cases := []addCase{
		{name: "the app repo", path: rig.RepoPath, wantKeys: []string{rig.RepoKey}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestWorldGetReturnsTheStoredFolder(t *testing.T) {
	w := rig.NewWorld()
	if _, err := w.Add(rig.RepoPath); err != nil {
		t.Fatal(err)
	}
	if got := w.Get(rig.RepoKey).Spec.Key; got != rig.RepoKey {
		t.Fatalf("stored key = %q", got)
	}
}
