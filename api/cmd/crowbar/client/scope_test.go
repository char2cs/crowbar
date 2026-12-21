package client

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestApplyHomeOverride(
	t *testing.T,
) {
	tests := []struct {
		name     string
		existing string
		override string
		want     string
		wantErr  bool
	}{
		{name: "a non empty override is exported", existing: "", override: "/tmp/x", want: "/tmp/x"},
		{name: "an empty override leaves the environment alone", existing: "/already/set", override: "", want: "/already/set"},
		{name: "a setenv failure is returned", existing: "/already/set", override: "/tmp/x\x00y", want: "/already/set", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CROWBAR_HOME", tt.existing)

			err := ApplyHomeOverride(tt.override)

			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, os.Getenv("CROWBAR_HOME"))
		})
	}
}

func TestSpaceThreadPath(
	t *testing.T,
) {
	tests := []struct {
		suffix string
		want   string
	}{
		{suffix: "/c1/rename?source=agent", want: "/v1/spaces/p1/threads/c1/rename?source=agent"},
		{suffix: "/c1/handoff", want: "/v1/spaces/p1/threads/c1/handoff"},
	}
	for _, tt := range tests {
		t.Run(tt.suffix, func(t *testing.T) {
			require.Equal(t, tt.want, SpaceThreadPath("p1", tt.suffix))
		})
	}
}
