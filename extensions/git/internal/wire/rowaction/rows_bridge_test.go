package rowaction_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/rowaction"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type rows struct {
	offered []rowaction.Facts
	listed  []checkout.Entry
}

func (r *rows) OfferListed(
	facts rowaction.Facts,
	listed []checkout.Entry,
) {
	r.offered = append(r.offered, facts)
	r.listed = listed
}

func (r *rows) Offer(facts rowaction.Facts) {
	r.offered = append(r.offered, facts)
}

type bridgeCase struct {
	name   string
	key    string
	path   *string
	branch string
}

func (tc bridgeCase) run(t *testing.T) {
	seen := &rows{}
	bridge := wire.New(seen)
	bridge.Written(spec.Folder{ID: "f1", Spec: spec.Spec{
		SpaceID: "s1",
		Key:     tc.key,
		Path:    tc.path,
		Style:   style.Style{Label: "label"},
		State:   spec.State{Phase: spec.PhaseFailed, Detail: "boom"},
	}})
	bridge.Offer("s1", folderstore.Entry{ID: "f1", Spec: record.Spec{
		Key:   tc.key,
		Path:  tc.path,
		Style: record.Style{Label: "label"},
		State: record.State{Phase: record.PhaseFailed, Detail: "boom"},
	}})
	bridge.OfferListed("s1", folderstore.Entry{ID: "f1", Spec: record.Spec{
		Key:   tc.key,
		Path:  tc.path,
		Style: record.Style{Label: "label"},
		State: record.State{Phase: record.PhaseFailed, Detail: "boom"},
	}}, []folderrepo.Worktree{{Path: "/w", Branch: "b", Prunable: true}})
	if !reflect.DeepEqual(seen.listed, []checkout.Entry{{Path: "/w", Branch: "b", Prunable: true}}) {
		t.Fatalf("listed = %+v", seen.listed)
	}
	path := ""
	if tc.path != nil {
		path = *tc.path
	}
	want := rowaction.Facts{ID: "f1", Key: tc.key, Space: "s1", Branch: tc.branch, Path: path, Phase: record.PhaseFailed, Detail: "boom"}
	if !reflect.DeepEqual(seen.offered, []rowaction.Facts{want, want, want}) {
		t.Fatalf("offered = %+v, want thrice %+v", seen.offered, want)
	}
}

func TestBridgeOffersTheFactsOfAFolder(t *testing.T) {
	path := "/work/wt"
	cases := []bridgeCase{
		{name: "worktree takes the label", key: "repo:/r/wt:/work/wt", path: &path, branch: "label"},
		{name: "placeholder takes the key branch", key: "repo:/r/branch:feat/x", branch: "feat/x"},
		{name: "a branch row with a path takes the label", key: "repo:/r/branch:feat/x", path: &path, branch: "label"},
		{name: "repo takes the label", key: "repo:/r", path: &path, branch: "label"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
