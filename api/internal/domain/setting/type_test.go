package setting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestParseType(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want setting.Type
	}{
		{"boolean", "boolean", setting.TypeBoolean},
		{"string", "string", setting.TypeString},
		{"number", "number", setting.TypeNumber},
		{"path", "path", setting.TypePath},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := setting.ParseType(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseType_Invalid(t *testing.T) {
	for _, raw := range []string{"", "integer", "Boolean"} {
		t.Run(raw, func(t *testing.T) {
			_, err := setting.ParseType(raw)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}
