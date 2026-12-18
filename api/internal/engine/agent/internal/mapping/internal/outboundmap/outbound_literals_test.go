package outboundmap_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/outboundmap"

	"github.com/stretchr/testify/assert"
)

func TestOutboundLiterals_Captured(t *testing.T) {
	literals := outboundmap.OutboundLiterals{"n": {}, "empty": {}}
	values := map[string]string{"n": "7", "empty": "", "other": "x"}
	tests := []struct {
		name string
		key  string
		want bool
	}{
		{name: "declared and valued", key: "n", want: true},
		{name: "declared but empty", key: "empty"},
		{name: "valued but not declared", key: "other"},
		{name: "unknown", key: "zzz"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, literals.Captured(test.key, values))
		})
	}
}
