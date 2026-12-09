package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

type labelCase struct {
	name    string
	setup   func(*world)
	key     string
	want    string
	wantErr func(*testing.T, error)
}

func TestLabelReadsTheStoredRecordOnly(t *testing.T) {
	cases := []labelCase{
		{
			name:  "a repo",
			setup: func(w *world) { w.edit(repoKey, func(f *discard.Folder) { f.Label = "crowbar" }) },
			key:   repoKey,
			want:  "crowbar",
		},
		{
			name:  "a worktree",
			setup: func(w *world) { w.edit(aKey, func(f *discard.Folder) { f.Label = "feat/a" }) },
			key:   aKey,
			want:  "feat/a",
		},
		{name: "an unknown row", setup: nothing, key: "wt:none", wantErr: requireType[discard.NotFoundError]},
		{name: "a failing listing", setup: failing("folders.list"), key: aKey, wantErr: requireIs(errBoom)},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc labelCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	got, err := w.service().Label(space, tc.key)
	requireOutcome(t, err, tc.wantErr)
	if got != tc.want {
		t.Fatalf("label = %q, want %q", got, tc.want)
	}
	requireQueries(t, w.queries, nil)
	requireCalls(t, w.calls, nil)
}
