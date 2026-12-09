package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func labelled(
	key string,
	label string,
) func(*world) {
	return func(w *world) {
		seedCounts(w)
		w.edit(key, func(f *discard.Folder) { f.Label = label })
	}
}

type answerCase struct {
	name    string
	setup   func(*world)
	request discard.CountRequest
	want    discard.Answer
	wantErr func(*testing.T, error)
}

func TestAnswerCarriesTheFolderAndItsCounts(t *testing.T) {
	cases := []answerCase{
		{
			name:    "a non-default branch with its tip counted when the box is ticked",
			setup:   labelled(aKey, "feat/a"),
			request: discard.CountRequest{Space: space, Key: aKey, DropBranch: true},
			want:    discard.Answer{Label: "feat/a", Branch: "feat/a", UncommittedFiles: 3, UnmergedCommits: 4},
		},
		{
			name:    "the default branch",
			setup:   labelled(defaultKey, "main"),
			request: discard.CountRequest{Space: space, Key: defaultKey},
			want:    discard.Answer{Label: "main", Branch: "main", DefaultBranch: true, UnmergedCommits: 5},
		},
		{
			name:    "a repo with several worktrees sums its keep-branch count",
			setup:   labelled(repoKey, "crowbar"),
			request: discard.CountRequest{Space: space, Key: repoKey},
			want:    discard.Answer{Label: "crowbar", Branch: "main", DefaultBranch: true, UncommittedFiles: 10, UnmergedCommits: 6},
		},
		{
			name:    "a placeholder has nothing at risk",
			setup:   seedCounts,
			request: discard.CountRequest{Space: space, Key: holderKey},
			want:    discard.Answer{Branch: "feat/p"},
		},
		{
			name:    "an unknown row",
			setup:   nothing,
			request: discard.CountRequest{Space: space, Key: "wt:none"},
			wantErr: requireType[discard.NotFoundError],
		},
		{
			name:    "a failing default branch read",
			setup:   failing("default-branch"),
			request: discard.CountRequest{Space: space, Key: bKey},
			wantErr: requireIs(errBoom),
		},
		{
			name:    "a failing assessment",
			setup:   failing("risks"),
			request: discard.CountRequest{Space: space, Key: bKey},
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc answerCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	got, err := w.service().Answer(tc.request)
	requireOutcome(t, err, tc.wantErr)
	if got != tc.want {
		t.Fatalf("answer = %+v, want %+v", got, tc.want)
	}
}
