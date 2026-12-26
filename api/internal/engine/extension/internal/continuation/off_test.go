package continuation_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
)

func TestOffNamesTheExtensionAndMatchesTheSentinel(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "git", in: "Git", want: "Git is off"},
		{name: "other", in: "Notes", want: "Notes is off"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := error(continuation.Off{Extension: tc.in})
			require.Equal(t, tc.want, err.Error())
			require.ErrorIs(t, err, continuation.ErrOff)
		})
	}
}
