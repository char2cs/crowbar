package switcher_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSwitcherSend_TheStagedProviderOnlyLaunchesWhenItDiffersFromTheCurrentOne(t *testing.T) {
	cases := []struct {
		name     string
		live     bool
		staged   string
		wantPlan []string
	}{
		{"a live claude switching to codex", true, "codex", []string{"codex"}},
		{"a live claude staying on claude", true, "claude", nil},
		{"a live claude with nothing staged", true, "", nil},
		{"a dead claude switching to codex", false, "codex", []string{"codex"}},
		{"a dead claude with nothing staged", false, "", []string{"claude"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newSwitching("claude", tc.live)

			got, err := s.send(t, tc.staged, nil)

			require.NoError(t, err)
			assert.Equal(t, tc.wantPlan, s.planned)
			if tc.wantPlan == nil {
				assert.Equal(t, submission.Submission{RunnerID: "typed"}, got)
			}
		})
	}
}
