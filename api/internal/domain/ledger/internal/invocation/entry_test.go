package invocation

import (
	"testing"

	"github.com/stretchr/testify/assert"

	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

func TestEntry_ClosedWhenAPostOrFailPhaseWasRecorded(t *testing.T) {
	cases := map[string]struct {
		phases []string
		want   bool
	}{
		"no phase":         {phases: nil, want: false},
		"only pre":         {phases: []string{ledgertool.Pre}, want: false},
		"pre then post":    {phases: []string{ledgertool.Pre, ledgertool.Post}, want: true},
		"pre then fail":    {phases: []string{ledgertool.Pre, ledgertool.Fail}, want: true},
		"fail without pre": {phases: []string{ledgertool.Fail}, want: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, entry{phases: tc.phases}.closed())
		})
	}
}
