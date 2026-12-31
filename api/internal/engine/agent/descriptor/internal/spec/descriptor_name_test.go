package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestDescriptor_WithoutADisplayNameItsIDReadsAsWords(t *testing.T) {
	cases := []struct{ id, displayName, want string }{
		{"my-agent", "Mine", "Mine"},
		{"agent", "", "Agent"},
		{"my-agent", "", "My Agent"},
		{"build__bot2-", "", "Build Bot2"},
		{"inHouse", "", "InHouse"},
		{"über-bot", "", "Über Bot"},
	}
	for _, tc := range cases {
		descriptor := spec.Descriptor{ID: tc.id, DisplayName: tc.displayName}
		assert.Equal(t, tc.want, descriptor.Name(), tc.id)
	}
}
