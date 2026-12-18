package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func TestWorkAtRiskAnswersWithTheShapeThePageReads(t *testing.T) {
	w := newWorld()
	atRisk(w)
	got, err := invoke(t, w, discard.ActionWorkAtRisk, invocation.Call{}, `{"folder":"wt:a","dropBranch":false}`)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"label":"","branch":"feat/a","defaultBranch":false,"uncommittedFiles":2,"unmergedCommits":1}`
	if got.Value != want {
		t.Fatalf("value = %s, want %s", got.Value, want)
	}
}

func TestFolderLabelAnswersAJSONString(t *testing.T) {
	w := newWorld()
	w.edit(aKey, func(folder *discard.Folder) { folder.Label = "Fix" })
	got, err := invoke(t, w, discard.ActionFolderLabel, invocation.Call{}, `{"folder":"wt:a"}`)
	if err != nil {
		t.Fatal(err)
	}
	if got.Value != `"Fix"` {
		t.Fatalf("value = %s", got.Value)
	}
}
