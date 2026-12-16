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

type paneDriver struct {
	panes    []shell.PaneEntry
	elements map[string]string
	failEval map[string]bool
	sent     []sentCall
}

func (d *paneDriver) Call(
	_ context.Context,
	op string,
	fields map[string]any,
) (
	shell.Reply,
	error,
) {
	d.sent = append(d.sent, sentCall{op: op, fields: fields})
	pane, _ := fields["pane"].(string)
	switch op {
	case "snapshot":
		return shell.Reply{State: shell.State{Panes: d.panes}}, nil
	case "pane.query":
		return shell.Reply{Elements: json.RawMessage(d.elements[pane])}, nil
	}
	if d.failEval[pane] {
		return shell.Reply{}, errDriver
	}
	return shell.Reply{Value: "ran in " + pane}, nil
}

func TestPanesWithoutAConfiguredPaneFindTheOneThatAnswers(t *testing.T) {
	driver := &paneDriver{
		panes:    []shell.PaneEntry{{ID: "p1"}, {ID: "p2", Focused: true}, {ID: "p3"}},
		elements: map[string]string{"p1": `[]`, "p2": `[]`, "p3": `[{"name":"Review changes"}]`},
		failEval: map[string]bool{"p2": true},
	}
	panes := shell.NewPanes(driver, "")
	ctx := context.Background()

	elements, err := panes.Query(ctx, "Review changes")
	require.NoError(t, err)
	require.JSONEq(t, `[{"name":"Review changes"}]`, elements)
	value, err := panes.Eval(ctx, "Review changes", "1")
	require.NoError(t, err)
	require.Equal(t, "ran in p1", value)

	driver.failEval["p1"], driver.failEval["p3"] = true, true
	_, err = panes.Eval(ctx, "Review changes", "1")
	require.ErrorIs(t, err, errDriver)
}

func TestPanesWithoutAConfiguredPaneNeedAShownPane(t *testing.T) {
	panes := shell.NewPanes(&paneDriver{}, "")
	_, err := panes.Query(context.Background(), "Send")
	require.ErrorIs(t, err, shell.ErrNoPane)
}
