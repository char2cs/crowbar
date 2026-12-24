package view_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/model"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/view"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/workbench"
)

func TestPanesAddressTheConfiguredPane(t *testing.T) {
	driver := &double.StubCaller{Reply: wire.Reply{Elements: json.RawMessage(`[{"name":"Send"}]`), Value: "2"}}
	panes := view.NewPanes(driver, "p1")
	ctx := context.Background()

	elements, err := panes.Query(ctx, "Send")
	require.NoError(t, err)
	require.JSONEq(t, `[{"name":"Send"}]`, elements)
	value, err := panes.Eval(ctx, "Send", "1+1")
	require.NoError(t, err)
	require.Equal(t, "2", value)
	require.Equal(t, []double.SentCall{
		{Op: "pane.query", Fields: map[string]any{"pane": "p1", "label": "Send"}},
		{Op: "pane.query", Fields: map[string]any{"pane": "p1", "label": "Send"}},
		{Op: "pane.eval", Fields: map[string]any{"pane": "p1", "script": "1+1"}},
	}, driver.Sent)

	failing := view.NewPanes(&double.StubCaller{Err: double.ErrDriver}, "p1")
	_, err = failing.Query(ctx, "Send")
	require.ErrorIs(t, err, double.ErrDriver)
	_, err = failing.Eval(ctx, "Send", "1")
	require.ErrorIs(t, err, double.ErrDriver)
}

type paneDriver struct {
	panes    []workbench.PaneEntry
	elements map[string]string
	failEval map[string]bool
	sent     []double.SentCall
}

func (d *paneDriver) Call(
	_ context.Context,
	op string,
	fields map[string]any,
) (
	wire.Reply,
	error,
) {
	d.sent = append(d.sent, double.SentCall{Op: op, Fields: fields})
	pane, _ := fields["pane"].(string)
	switch op {
	case "snapshot":
		return wire.Reply{State: model.State{Panes: d.panes}}, nil
	case "pane.query":
		return wire.Reply{Elements: json.RawMessage(d.elements[pane])}, nil
	}
	if d.failEval[pane] {
		return wire.Reply{}, double.ErrDriver
	}
	return wire.Reply{Value: "ran in " + pane}, nil
}

type panesCase struct {
	name         string
	panes        []workbench.PaneEntry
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
	panes := view.NewPanes(driver, "")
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
	shown := []workbench.PaneEntry{{ID: "p1"}, {ID: "p2", Focused: true}, {ID: "p3"}}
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
			wantErr:      view.ErrNoPane,
			wantQueried:  []string{"p2", "p1", "p3"},
		},
		{
			name:    "no pane shown",
			wantErr: view.ErrNoPane,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestPanesEvalReportsTheFailureOfTheLocatedPane(t *testing.T) {
	driver := &paneDriver{
		panes:    []workbench.PaneEntry{{ID: "p1"}, {ID: "p2"}},
		elements: map[string]string{"p1": `[]`, "p2": `[{"name":"x"}]`},
		failEval: map[string]bool{"p1": false, "p2": true},
	}
	_, err := view.NewPanes(driver, "").Eval(context.Background(), "x", "1")
	require.ErrorIs(t, err, double.ErrDriver)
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
		if call.Op != op {
			continue
		}
		pane, _ := call.Fields["pane"].(string)
		ids = append(ids, pane)
	}
	return ids
}

func TestAPageThatDidNotAnswerIsAPaneThatIsNotThereYet(t *testing.T) {
	unanswered := &wire.RefusedError{Op: "pane.query", Message: "the pane's page did not answer"}
	other := &wire.RefusedError{Op: "pane.query", Message: "the shell is closing"}
	tests := []struct {
		name   string
		err    error
		noPane bool
	}{
		{name: "the page dropped the question", err: unanswered, noPane: true},
		{name: "any other refusal stays a failure", err: other},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			panes := view.NewPanes(&double.StubCaller{Err: tc.err}, "p1")

			_, queryErr := panes.Query(context.Background(), "Send")
			_, evalErr := panes.Eval(context.Background(), "Send", "1")

			require.ErrorIs(t, queryErr, tc.err)
			require.ErrorIs(t, evalErr, tc.err)
			require.Equal(t, tc.noPane, errors.Is(queryErr, view.ErrNoPane))
			require.Equal(t, tc.noPane, errors.Is(evalErr, view.ErrNoPane))
		})
	}
}
