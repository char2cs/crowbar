package courier_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
)

func TestPullDropsInvalidAnswers(t *testing.T) {
	tests := []struct {
		name  string
		reply answer
	}{
		{"undeclared submit", answer{items: footerItem(t, "repo.other", `[]`)}},
		{"empty submit", answer{items: footerItem(t, "", `[]`)}},
		{"field without id", answer{items: footerItem(t, repoApply, `[{"Id":"","Label":"Where"}]`)}},
		{"field without label", answer{items: footerItem(t, repoApply, `[{"Id":"where","Label":""}]`)}},
		{"repeated field id", answer{items: footerItem(t, repoApply, `[{"Id":"a","Label":"A"},{"Id":"a","Label":"B"}]`)}},
		{"no footer item", answer{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			answers := readyAnswers(t)
			answers[repoExt] = tc.reply
			r := newRig(t, answers, &fakeClock{})

			got, err := r.flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

			require.NoError(t, err)
			require.Equal(t, []extension.ID{flowExt, otherExt}, extensionsOf(got))
		})
	}
}
