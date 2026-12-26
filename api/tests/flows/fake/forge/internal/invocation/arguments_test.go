package invocation

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestArgumentsStarts(t *testing.T) {
	tests := []struct {
		name   string
		args   Arguments
		prefix []string
		want   bool
	}{
		{name: "match", args: Arguments{"pr", "list", "--json"}, prefix: []string{"pr", "list"}, want: true},
		{name: "shorter than prefix", args: Arguments{"pr"}, prefix: []string{"pr", "list"}},
		{name: "mismatch", args: Arguments{"mr", "list"}, prefix: []string{"pr", "list"}},
		{name: "empty prefix", args: Arguments{"pr"}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.args.Starts(tt.prefix...))
		})
	}
}

func TestArgumentsFlag(t *testing.T) {
	tests := []struct {
		name string
		args Arguments
		want string
	}{
		{name: "value follows", args: Arguments{"--head", "feature"}, want: "feature"},
		{name: "absent", args: Arguments{"pr"}, want: "fallback"},
		{name: "last without value", args: Arguments{"pr", "--head"}, want: "fallback"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.args.Flag("--head", "fallback"))
		})
	}
}

func TestArgumentsAt(t *testing.T) {
	args := Arguments{"api", "user"}
	require.Equal(t, "user", args.At(1))
	require.Empty(t, args.At(2))
}
