package apistate_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apistate"

	"github.com/stretchr/testify/assert"
)

func TestMemoryWithdrawAndRestore(t *testing.T) {
	tests := []struct {
		name     string
		literal  bool
		wantLits int
	}{
		{"plain value is put back", false, 0},
		{"literal value is put back as a literal", true, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mem := apistate.NewMemory()
			if tc.literal {
				mem.StoreLiteral("f", "v")
			} else {
				mem.Store("f", "v")
			}

			prior := mem.Withdraw(map[string]string{"f": "path"})
			merged, _ := mem.Outbound(nil)
			assert.NotContains(t, merged, "f")

			mem.Restore("f", prior["f"])
			merged, literals := mem.Outbound(nil)
			assert.Equal(t, "v", merged["f"])
			assert.Len(t, literals, tc.wantLits)
		})
	}
	assert.Nil(t, apistate.NewMemory().Withdraw(nil))
}
