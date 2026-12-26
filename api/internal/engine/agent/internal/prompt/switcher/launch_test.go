package switcher_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	typed    = "typed"
	launched = "launched"
)

func TestSwitcherSend_TheStagedProviderOnlyLaunchesWhenItDiffersFromTheCurrentOne(t *testing.T) {
	cases := []struct {
		name     string
		start    func(string) *switching
		staged   string
		wantPlan []string
		wantSent string
	}{
		{"a live claude switching to codex", newLiveSwitching, "codex", []string{"codex"}, launched},
		{"a live claude staying on claude", newLiveSwitching, "claude", nil, typed},
		{"a live claude with nothing staged", newLiveSwitching, "", nil, typed},
		{"a dead claude switching to codex", newSwitching, "codex", []string{"codex"}, launched},
		{"a dead claude with nothing staged", newSwitching, "", []string{"claude"}, launched},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.start("claude")

			got, err := s.send(t, tc.staged, nil)

			require.NoError(t, err)
			assert.Equal(t, tc.wantPlan, s.planned)
			assert.Equal(t, tc.wantSent, got.RunnerID)
		})
	}
}
