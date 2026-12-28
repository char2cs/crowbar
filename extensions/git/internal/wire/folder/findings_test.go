package folder_test

import (
	"reflect"
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

func TestRefresherHandsWhatMayHoldIgnoreRulesToTheSync(t *testing.T) {
	source := &folders{listed: []spec.Folder{hostFolder("f2", treeKey, treePath, "feat")}}
	run := &recorder{entries: []porcelain.Entry{
		{Path: "scratch/venv/", Kind: porcelain.KindIgnored},
		{Path: "new/", Kind: porcelain.KindUntracked},
		{Path: "new.go", Kind: porcelain.KindUntracked},
		{Path: "out.log", Kind: porcelain.KindIgnored},
		{Path: "own/.gitignore", Kind: porcelain.KindIgnored},
		{Path: "sub/", Kind: porcelain.KindModified},
	}}
	if err := run.refresher(source, nil).Refresh(spaceID, storedTree()); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if want := []string{"scratch/venv/", "own/.gitignore"}; !reflect.DeepEqual(run.ignored.IgnoredEntries, want) {
		t.Fatalf("ignored = %v, want %v", run.ignored.IgnoredEntries, want)
	}
	if want := []string{"new/"}; !reflect.DeepEqual(run.ignored.UntrackedEntries, want) {
		t.Fatalf("untracked = %v, want %v", run.ignored.UntrackedEntries, want)
	}
}
