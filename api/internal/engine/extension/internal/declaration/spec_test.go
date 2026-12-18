package declaration_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
)

var errRefused = errors.New("refused")

type decodeCase struct {
	name     string
	manifest string
	decode   func(manifest []byte) (bundle.UnpackSpec, error)
	want     bundle.UnpackSpec
	wantErr  error
}

func TestDecoder_Decode(t *testing.T) {
	tests := []decodeCase{
		{
			name:     "the decoded spec is returned",
			manifest: "demo",
			decode: func(manifest []byte) (bundle.UnpackSpec, error) {
				return bundle.UnpackSpec{ID: string(manifest)}, nil
			},
			want: bundle.UnpackSpec{ID: "demo"},
		},
		{
			name:     "the decoder error is returned",
			manifest: "bad",
			decode: func([]byte) (bundle.UnpackSpec, error) {
				return bundle.UnpackSpec{}, errRefused
			},
			wantErr: errRefused,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c decodeCase) check(t *testing.T) {
	got, err := declaration.Decoder(c.decode).Decode([]byte(c.manifest))

	require.ErrorIs(t, err, c.wantErr)
	require.Equal(t, c.want, got)
}
