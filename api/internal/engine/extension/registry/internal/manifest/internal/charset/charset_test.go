package charset_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
)

func TestPredicates(t *testing.T) {
	tests := []struct {
		name  string
		check func(string) bool
		value string
		want  bool
	}{
		{"token", charset.IsToken, "git.rename-1_x", true},
		{"token with a space", charset.IsToken, "a b", false},
		{"token empty", charset.IsToken, "", false},
		{"host", charset.IsHost, "avatars.githubusercontent.com", true},
		{"host with a space", charset.IsHost, "a b", false},
		{"host empty", charset.IsHost, "", false},
		{"env name", charset.IsEnvName, "GIT_OPTIONAL_LOCKS", true},
		{"env name with a dash", charset.IsEnvName, "A-B", false},
		{"env name starting with a digit", charset.IsEnvName, "1A", false},
		{"digits", charset.IsDigits, "0123", true},
		{"digits with a letter", charset.IsDigits, "01a", false},
		{"digest", charset.IsDigest, strings.Repeat("a", 64), true},
		{"digest too short", charset.IsDigest, "abc", false},
		{"digest upper case", charset.IsDigest, strings.Repeat("A", 64), false},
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
			assert.Equal(t, tt.want, charset.IsIdentifier(tt.value, tt.joiner))
		})
	}
}
