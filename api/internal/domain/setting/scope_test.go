package setting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestParseScope(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want setting.Scope
	}{
		{"global", "global", setting.ScopeGlobal},
		{"space", "space", setting.ScopeSpace},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := setting.ParseScope(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseScope_Invalid(t *testing.T) {
	for _, raw := range []string{"", "workspace", "Global"} {
		t.Run(raw, func(t *testing.T) {
			_, err := setting.ParseScope(raw)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}
