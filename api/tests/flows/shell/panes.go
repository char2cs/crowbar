package shell

import (
	"context"
	"fmt"
)

const (
	opPaneQuery = "pane.query"
	opPaneEval  = "pane.eval"
	fieldPane   = "pane"
	fieldLabel  = "label"
	fieldScript = "script"
)

type Panes struct {
	driver caller
	pane   string
}

func NewPanes(
	driver caller,
	pane string,
) Panes {
	return Panes{driver: driver, pane: pane}
}

func (p Panes) Query(
	ctx context.Context,
	label string,
) (
	elements string,
	err error,
) {
	reply, err := p.driver.Call(ctx, opPaneQuery, map[string]any{fieldPane: p.pane, fieldLabel: label})
	if err != nil {
		return "", fmt.Errorf("query pane %q: %w", label, err)
	}
	return string(reply.Elements), nil
}

func (p Panes) Eval(
	ctx context.Context,
	label string,
	script string,
) (
	value string,
	err error,
) {
	reply, err := p.driver.Call(ctx, opPaneEval, map[string]any{fieldPane: p.pane, fieldScript: script})
	if err != nil {
		return "", fmt.Errorf("eval in pane %q: %w", label, err)
	}
	return reply.Value, nil
}
