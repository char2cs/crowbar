package shell_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func TestPanesAddressTheConfiguredPane(t *testing.T) {
	driver := &stubCaller{reply: shell.Reply{Elements: json.RawMessage(`[{"name":"Send"}]`), Value: "2"}}
	panes := shell.NewPanes(driver, "p1")
	ctx := context.Background()

	elements, err := panes.Query(ctx, "Send")
	require.NoError(t, err)
	require.JSONEq(t, `[{"name":"Send"}]`, elements)
	value, err := panes.Eval(ctx, "Send", "1+1")
	require.NoError(t, err)
	require.Equal(t, "2", value)
	require.Equal(t, []sentCall{
		{op: "pane.query", fields: map[string]any{"pane": "p1", "label": "Send"}},
		{op: "pane.eval", fields: map[string]any{"pane": "p1", "script": "1+1"}},
	}, driver.sent)

	failing := shell.NewPanes(&stubCaller{err: errDriver}, "p1")
	_, err = failing.Query(ctx, "Send")
	require.ErrorIs(t, err, errDriver)
	_, err = failing.Eval(ctx, "Send", "1")
	require.ErrorIs(t, err, errDriver)
}
