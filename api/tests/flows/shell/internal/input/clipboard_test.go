package input_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/input"
)

func TestClipboardSendsTheSourceItWasGiven(t *testing.T) {
	tests := []struct {
		name string
		set  func(input.Clipboard) error
		want map[string]any
	}{
		{name: "text", set: func(c input.Clipboard) error { return c.SetText(context.Background(), "hi") }, want: map[string]any{"text": "hi"}},
		{name: "image", set: func(c input.Clipboard) error { return c.SetImage(context.Background(), "/a.png") }, want: map[string]any{"image": "/a.png"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driver := &double.StubCaller{}
			require.NoError(t, tc.set(input.NewClipboard(driver)))
			require.Equal(t, []double.SentCall{{Op: "clipboard.set", Fields: tc.want}}, driver.Sent)
		})
	}
}

func TestClipboardReportsTheDriverFailure(t *testing.T) {
	clipboard := input.NewClipboard(&double.StubCaller{Err: double.ErrDriver})
	require.ErrorIs(t, clipboard.SetText(context.Background(), "hi"), double.ErrDriver)
	require.ErrorIs(t, clipboard.SetImage(context.Background(), "/a.png"), double.ErrDriver)
}
