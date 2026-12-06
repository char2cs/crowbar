package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestIDValidate(t *testing.T) {
	tests := []struct {
		name    string
		id      scenario.ID
		wantErr error
	}{
		{name: "valid", id: "UF-THR-03"},
		{name: "wrong prefix", id: "XX-THR-03", wantErr: scenario.ErrInvalidID},
		{name: "lowercase area", id: "UF-thr-03", wantErr: scenario.ErrInvalidID},
		{name: "empty area", id: "UF--03", wantErr: scenario.ErrInvalidID},
		{name: "short number", id: "UF-THR-3", wantErr: scenario.ErrInvalidID},
		{name: "letters in number", id: "UF-THR-0a", wantErr: scenario.ErrInvalidID},
		{name: "missing part", id: "UF-THR", wantErr: scenario.ErrInvalidID},
		{name: "empty", id: "", wantErr: scenario.ErrInvalidID},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.id.Validate(), tc.wantErr)
		})
	}
}

func TestIDArea(t *testing.T) {
	tests := []struct {
		name string
		id   scenario.ID
		want string
	}{
		{name: "valid", id: "UF-THR-03", want: "THR"},
		{name: "malformed", id: "UF-THR", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.id.Area())
		})
	}
}
