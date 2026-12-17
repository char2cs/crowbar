package shell_test

import (
	"context"
	"encoding/json"
	"strings"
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

type panesCase struct {
	name         string
	panes        []shell.PaneEntry
	elements     map[string]string
	wantElements string
	wantEval     string
	wantErr      error
	wantQueried  []string
}

func (tt panesCase) run(
	t *testing.T,
) {
	driver := &paneDriver{panes: tt.panes, elements: tt.elements}
	panes := shell.NewPanes(driver, "")
	ctx := context.Background()

	elements, queryErr := panes.Query(ctx, "x")
	queried := driver.queried()
	value, evalErr := panes.Eval(ctx, "x", "1")

	if tt.wantErr != nil && tt.panes == nil {
		require.ErrorIs(t, queryErr, tt.wantErr)
		require.ErrorIs(t, evalErr, tt.wantErr)
		return
	}
	require.NoError(t, queryErr)
	require.Equal(t, tt.wantElements, normalise(elements))
	require.Equal(t, tt.wantQueried, queried)
	if tt.wantErr != nil {
		require.ErrorIs(t, evalErr, tt.wantErr)
		return
	}
	require.NoError(t, evalErr)
	require.Equal(t, tt.wantEval, value)
}

func TestPanesWithoutAConfiguredPane(t *testing.T) {
	shown := []shell.PaneEntry{{ID: "p1"}, {ID: "p2", Focused: true}, {ID: "p3"}}
	tests := []panesCase{
		{
			name:         "focused pane first",
			panes:        shown,
			elements:     map[string]string{"p1": `[{"name":"a"}]`, "p2": `[{"name":"b"}]`},
			wantElements: `[{"name":"b"}]`,
			wantEval:     "ran in p2",
			wantQueried:  []string{"p2"},
		},
		{
			name:         "skips the empty pane",
			panes:        shown,
			elements:     map[string]string{"p1": `[]`, "p2": `[]`, "p3": `[{"name":"c"}]`},
			wantElements: `[{"name":"c"}]`,
			wantEval:     "ran in p3",
			wantQueried:  []string{"p2", "p1", "p3"},
		},
		{
			name:         "no pane matches",
			panes:        shown,
			elements:     map[string]string{"p1": `[]`, "p2": `[]`, "p3": `[]`},
			wantElements: "[]",
			wantErr:      shell.ErrNoPane,
			wantQueried:  []string{"p2", "p1", "p3"},
		},
		{
			name:    "no pane shown",
			wantErr: shell.ErrNoPane,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestPanesEvalReportsTheFailureOfTheLocatedPane(t *testing.T) {
	driver := &paneDriver{
		panes:    []shell.PaneEntry{{ID: "p1"}, {ID: "p2"}},
		elements: map[string]string{"p1": `[]`, "p2": `[{"name":"x"}]`},
		failEval: map[string]bool{"p1": false, "p2": true},
	}
	_, err := shell.NewPanes(driver, "").Eval(context.Background(), "x", "1")
	require.ErrorIs(t, err, errDriver)
	require.Equal(t, []string{"p2"}, driver.evaluated())
}

func normalise(elements string) string {
	return strings.ReplaceAll(elements, " ", "")
}

func (d *paneDriver) queried() []string {
	return d.panesOf("pane.query")
}

func (d *paneDriver) evaluated() []string {
	return d.panesOf("pane.eval")
}

func (d *paneDriver) panesOf(op string) (ids []string) {
	for _, call := range d.sent {
		if call.op != op {
			continue
		}
		pane, _ := call.fields["pane"].(string)
		ids = append(ids, pane)
	}
	return ids
}
