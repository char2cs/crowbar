package set_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
)

type testCheckRejectsUndeclaredNamesCase struct {
	name   string
	change func(*set.Contributions)
	bad    bool
}

func TestCheckRejectsUndeclaredNames(t *testing.T) {
	tests := []testCheckRejectsUndeclaredNamesCase{
		{"known names", func(s *set.Contributions) {
			s.Decorations = []string{"row.subtitle", "row.badges", "thread-header.chips", "thread.notices"}
			s.Slots = []string{"new-thread.footer"}
			s.Constraints = []string{"move", "file-write"}
		}, false},
		{"unknown slot", func(s *set.Contributions) { s.Slots = []string{"somewhere"} }, true},
		{"unknown constraint", func(s *set.Contributions) { s.Constraints = []string{"nothing"} }, true},
		{"repeated decoration", func(s *set.Contributions) { s.Decorations = []string{"row.badges", "row.badges"} }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckRejectsUndeclaredNamesCase) run(
	t *testing.T,
) {
	var declared set.Contributions
	tt.change(&declared)

	err := set.Check(declared)

	if tt.bad {
		require.ErrorIs(t, err, check.ErrRejected)
		return
	}
	require.NoError(t, err)
}
