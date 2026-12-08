package shell_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func TestClipboardSendsTheSourceItWasGiven(t *testing.T) {
	tests := []struct {
		name string
		set  func(shell.Clipboard) error
		want map[string]any
	}{
		{name: "text", set: func(c shell.Clipboard) error { return c.SetText(context.Background(), "hi") }, want: map[string]any{"text": "hi"}},
		{name: "image", set: func(c shell.Clipboard) error { return c.SetImage(context.Background(), "/a.png") }, want: map[string]any{"image": "/a.png"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driver := &stubCaller{}
			require.NoError(t, tc.set(shell.NewClipboard(driver)))
			require.Equal(t, []sentCall{{op: "clipboard.set", fields: tc.want}}, driver.sent)
		})
	}
}

func TestClipboardReportsTheDriverFailure(t *testing.T) {
	clipboard := shell.NewClipboard(&stubCaller{err: errDriver})
	require.ErrorIs(t, clipboard.SetText(context.Background(), "hi"), errDriver)
	require.ErrorIs(t, clipboard.SetImage(context.Background(), "/a.png"), errDriver)
}
