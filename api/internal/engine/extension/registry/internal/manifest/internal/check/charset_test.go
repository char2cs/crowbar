package check_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
)

func TestPredicates(t *testing.T) {
	tests := []struct {
		name  string
		check func(string) bool
		value string
		want  bool
	}{
		{"token", check.IsToken, "git.rename-1_x", true},
		{"token with a space", check.IsToken, "a b", false},
		{"token empty", check.IsToken, "", false},
		{"host", check.IsHost, "avatars.githubusercontent.com", true},
		{"host with a space", check.IsHost, "a b", false},
		{"host empty", check.IsHost, "", false},
		{"env name", check.IsEnvName, "GIT_OPTIONAL_LOCKS", true},
		{"env name with a dash", check.IsEnvName, "A-B", false},
		{"env name starting with a digit", check.IsEnvName, "1A", false},
		{"digits", check.IsDigits, "0123", true},
		{"digits with a letter", check.IsDigits, "01a", false},
		{"digest", check.IsDigest, strings.Repeat("a", 64), true},
		{"digest too short", check.IsDigest, "abc", false},
		{"digest upper case", check.IsDigest, strings.Repeat("A", 64), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.check(tt.value))
		})
	}
}

func TestIsIdentifier(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		joiner rune
		want   bool
	}{
		{"lower case with a joiner", "my-ext", '-', true},
		{"single letter", "a", '-', true},
		{"starts with a digit", "1a", '-', false},
		{"upper case", "Abc", '-', false},
		{"other joiner", "my_ext", '-', false},
		{"empty", "", '-', false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, check.IsIdentifier(tt.value, tt.joiner))
		})
	}
}
