package kind_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestIDValidate(t *testing.T) {
	tests := []struct {
		name    string
		id      kind.ID
		wantErr error
	}{
		{name: "valid", id: "UF-THR-03"},
		{name: "wrong prefix", id: "XX-THR-03", wantErr: kind.ErrInvalidID},
		{name: "lowercase area", id: "UF-thr-03", wantErr: kind.ErrInvalidID},
		{name: "empty area", id: "UF--03", wantErr: kind.ErrInvalidID},
		{name: "short number", id: "UF-THR-3", wantErr: kind.ErrInvalidID},
		{name: "letters in number", id: "UF-THR-0a", wantErr: kind.ErrInvalidID},
		{name: "missing part", id: "UF-THR", wantErr: kind.ErrInvalidID},
		{name: "empty", id: "", wantErr: kind.ErrInvalidID},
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
		id   kind.ID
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
