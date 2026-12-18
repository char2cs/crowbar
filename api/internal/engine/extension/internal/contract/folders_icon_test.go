package contract_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func pngImage(
	padding int,
) (
	image []byte,
) {
	header := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	return append(bytes.Clone(header), make([]byte, padding)...)
}

func TestFoldersPutIcon(t *testing.T) {
	notImage := wit.ErrorInvalid{Value: "invalid: icon must be an image file"}
	tests := []struct {
		name  string
		image []byte
		err   error
		want  wit.Result[string, wit.Error]
	}{
		{name: "a png", image: pngImage(0), want: wit.Result[string, wit.Error]{Ok: "image:abc"}},
		{name: "exactly two mebibytes", image: pngImage(model.MaxFolderIcon - 8), want: wit.Result[string, wit.Error]{Ok: "image:abc"}},
		{
			name:  "over two mebibytes",
			image: pngImage(model.MaxFolderIcon),
			want:  wit.Result[string, wit.Error]{Err: wit.ErrorInvalid{Value: "invalid: icon exceeds 2097152 bytes"}, Failed: true},
		},
		{name: "text", image: []byte("hello"), want: wit.Result[string, wit.Error]{Err: notImage, Failed: true}},
		{name: "empty", want: wit.Result[string, wit.Error]{Err: notImage, Failed: true}},
		{
			name:  "the store fails",
			image: pngImage(0),
			err:   model.Failed{Reason: "disk"},
			want:  wit.Result[string, wit.Error]{Err: wit.ErrorFailed{Value: "contract: folders put-icon: failed: disk"}, Failed: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.iconErr = tt.err

			result, err := w.api().PutIcon(w.userCtx(t), tt.image)

			require.NoError(t, err)
			require.Equal(t, tt.want, result)
		})
	}
}
