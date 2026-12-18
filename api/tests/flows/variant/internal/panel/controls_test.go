package panel_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/journal"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/panel"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

func newControls() *panel.Controls {
	return &panel.Controls{Log: &journal.Log{FailOn: map[string]error{}}}
}

func TestControlsRecordEachInteraction(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		op   string
		call func(*panel.Controls) error
	}{
		{"key:ctrl+k", func(c *panel.Controls) error { return c.Key(ctx, "ctrl+k") }},
		{"click:Send:left:2", func(c *panel.Controls) error { return c.Click(ctx, "Send", "left", 2) }},
		{"drag:a:b", func(c *panel.Controls) error { return c.Drag(ctx, "a", "b") }},
		{"clipboard-text:hi", func(c *panel.Controls) error { return c.SetText(ctx, "hi") }},
		{"clipboard-image:p.png", func(c *panel.Controls) error { return c.SetImage(ctx, "p.png") }},
		{"menu:File>Open", func(c *panel.Controls) error { return c.Activate(ctx, []string{"File", "Open"}) }},
		{"type:abc", func(c *panel.Controls) error { return c.Type(ctx, "abc") }},
		{"advance:1s", func(c *panel.Controls) error { return c.Advance(ctx, time.Second) }},
		{"settled", func(c *panel.Controls) error { return c.Settled(ctx) }},
	}
	errFail := errors.New("fail")
	for _, tc := range tests {
		t.Run(tc.op, func(t *testing.T) {
			c := newControls()
			c.FailOn[tc.op] = errFail
			require.ErrorIs(t, tc.call(c), errFail)
			require.Equal(t, []string{tc.op}, c.Ops())
		})
	}
}

func TestControlsAnswerQueriesFromTheirState(t *testing.T) {
	c := newControls()
	c.PaneText = "text"
	c.PaneValue = "value"
	text, err := c.Query(context.Background(), "pane")
	require.NoError(t, err)
	require.Equal(t, "text", text)
	value, err := c.Eval(context.Background(), "pane", "1+1")
	require.NoError(t, err)
	require.Equal(t, "value", value)
	require.Equal(t, []string{"query:pane", "eval:pane:1+1"}, c.Ops())
}

func TestControlsSnapshotLateThenRelaunched(t *testing.T) {
	c := newControls()
	c.Elements = []observe.Element{{Text: "old"}}
	c.Relaunched = []observe.Element{{Text: "new"}}
	c.Late = 1
	late, err := c.Snapshot(context.Background())
	require.NoError(t, err)
	require.Nil(t, late)
	before, err := c.Snapshot(context.Background())
	require.NoError(t, err)
	require.Equal(t, "old", before[0].Text)
	require.NoError(t, c.Restart(context.Background()))
	after, err := c.Snapshot(context.Background())
	require.NoError(t, err)
	require.Equal(t, "new", after[0].Text)
	require.True(t, c.Restarted)
}
