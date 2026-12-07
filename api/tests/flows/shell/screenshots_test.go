package shell_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

type shotCase struct {
	name    string
	reply   shell.Reply
	err     error
	want    string
	wantErr bool
}

func checkShot(
	t *testing.T,
	tc shotCase,
) {
	t.Helper()
	shots := shell.NewScreenshots(&stubCaller{reply: tc.reply, err: tc.err})
	png, err := shots.Screenshot(context.Background())
	if tc.wantErr {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	require.Equal(t, tc.want, string(png))
}

func TestScreenshotsDecodeThePng(t *testing.T) {
	tests := []shotCase{
		{name: "png", reply: shell.Reply{PNG: "cG5n"}, want: "png"},
		{name: "refused", err: errDriver, wantErr: true},
		{name: "not base64", reply: shell.Reply{PNG: "!"}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkShot(t, tc)
		})
	}
}
