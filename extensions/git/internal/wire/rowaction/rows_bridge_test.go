package rowaction_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/rowaction"
)

type rows struct {
	offered []rowaction.Facts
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
	path := ""
	if tc.path != nil {
		path = *tc.path
	}
	want := rowaction.Facts{ID: "f1", Key: tc.key, Space: "s1", Branch: tc.branch, Path: path, Phase: record.PhaseFailed, Detail: "boom"}
	if !reflect.DeepEqual(seen.offered, []rowaction.Facts{want, want}) {
		t.Fatalf("offered = %+v, want twice %+v", seen.offered, want)
	}
}

func TestBridgeOffersTheFactsOfAFolder(t *testing.T) {
	path := "/work/wt"
	cases := []bridgeCase{
		{name: "worktree takes the label", key: "repo:/r/wt:/work/wt", path: &path, branch: "label"},
		{name: "placeholder takes the key branch", key: "repo:/r/branch:feat/x", branch: "feat/x"},
		{name: "repo takes the label", key: "repo:/r", path: &path, branch: "label"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
