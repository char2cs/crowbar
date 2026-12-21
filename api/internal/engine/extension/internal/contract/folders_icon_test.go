package contract_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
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
	notImage := wittypes.ErrorInvalid{Value: "invalid: icon must be an image file"}
	tests := []struct {
		name  string
		image []byte
		err   error
		want  witabi.Result[string, wittypes.Error]
	}{
		{name: "a png", image: pngImage(0), want: witabi.Result[string, wittypes.Error]{Ok: "image:abc"}},
		{name: "exactly two mebibytes", image: pngImage(quota.MaxFolderIcon - 8), want: witabi.Result[string, wittypes.Error]{Ok: "image:abc"}},
		{
			name:  "over two mebibytes",
			image: pngImage(quota.MaxFolderIcon),
			want:  witabi.Result[string, wittypes.Error]{Err: wittypes.ErrorInvalid{Value: "invalid: icon exceeds 2097152 bytes"}, Failed: true},
		},
		{name: "text", image: []byte("hello"), want: witabi.Result[string, wittypes.Error]{Err: notImage, Failed: true}},
		{name: "empty", want: witabi.Result[string, wittypes.Error]{Err: notImage, Failed: true}},
		{
			name:  "the store fails",
			image: pngImage(0),
			err:   fault.Failed{Reason: "disk"},
			want:  witabi.Result[string, wittypes.Error]{Err: wittypes.ErrorFailed{Value: "contract: folders put-icon: failed: disk"}, Failed: true},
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
