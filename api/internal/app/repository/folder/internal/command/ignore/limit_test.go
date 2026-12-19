package ignore_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
)

func repeated(
	count int,
	size int,
) (
	patterns []string,
) {
	patterns = make([]string, count)
	for i := range patterns {
		patterns[i] = strings.Repeat("a", size)
	}
	return patterns
}

func ignoreListOf(
	t *testing.T,
	patterns []string,
) ignore.IgnoreSet {
	t.Helper()
	return setIgnoreOf(t, func(c *ignore.IgnoreSet) { c.Patterns = patterns })
}

func TestIgnoreLimit_ListsAtTheLimitsAreAccepted(t *testing.T) {
	current := spy.OwnedFixture(t)
	tests := []struct {
		name     string
		patterns []string
	}{
		{"count limit", repeated(1000, 1)},
		{"length limit", repeated(1, 1024)},
		{"total limit", repeated(64, 1024)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := ignoreListOf(t, tc.patterns)

			got := spy.Applied(t, cmd, &current)

			assert.Equal(t, tc.patterns, got.Ignore["repo"])
		})
	}
}

func TestIgnoreLimit_ListsOverTheLimitsAreRefused(t *testing.T) {
	current := spy.OwnedFixture(t)
	tests := []struct {
		name     string
		patterns []string
		want     error
	}{
		{"count limit", repeated(1001, 1), ignore.ErrIgnoreTooManyList},
		{"length limit", repeated(1, 1025), ignore.ErrIgnoreTooLong},
		{"total limit", repeated(65, 1024), ignore.ErrIgnoreTooLarge},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := ignoreListOf(t, tc.patterns)

			require.ErrorIs(t, cmd.Validate(&current), tc.want)
		})
	}
}
