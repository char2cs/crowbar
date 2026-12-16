package shell

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

const (
	opPaneQuery = "pane.query"
	opPaneEval  = "pane.eval"
	fieldPane   = "pane"
	fieldLabel  = "label"
	fieldScript = "script"
	noElements  = "[]"
)

var ErrNoPane = errors.New("shell: no pane in the shown tab answered")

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
	candidates, err := p.candidates(ctx)
	if err != nil {
		return "", fmt.Errorf("query pane %q: %w", label, err)
	}
	for _, pane := range candidates {
		reply, callErr := p.driver.Call(ctx, opPaneQuery, map[string]any{fieldPane: pane, fieldLabel: label})
		if callErr != nil {
			err = errors.Join(err, callErr)
			continue
		}
		elements = string(reply.Elements)
		if elements != noElements {
			return elements, nil
		}
	}
	if err != nil {
		return "", fmt.Errorf("query pane %q: %w", label, err)
	}
	return noElements, nil
}

func (p Panes) Eval(
	ctx context.Context,
	label string,
	script string,
) (
	value string,
	err error,
) {
	candidates, err := p.candidates(ctx)
	if err != nil {
		return "", fmt.Errorf("eval in pane %q: %w", label, err)
	}
	for _, pane := range candidates {
		reply, callErr := p.driver.Call(ctx, opPaneEval, map[string]any{fieldPane: pane, fieldScript: script})
		if callErr == nil {
			return reply.Value, nil
		}
		err = errors.Join(err, callErr)
	}
	return "", fmt.Errorf("eval in pane %q: %w", label, err)
}

func (p Panes) candidates(
	ctx context.Context,
) (
	ids []string,
	err error,
) {
	if p.pane != "" {
		return []string{p.pane}, nil
	}
	reply, err := p.driver.Call(ctx, opSnapshot, nil)
	if err != nil {
		return nil, fmt.Errorf("list panes: %w", err)
	}
	panes := slices.Clone(reply.Panes)
	slices.SortStableFunc(panes, func(a, b PaneEntry) int { return boolRank(b.Focused) - boolRank(a.Focused) })
	for _, pane := range panes {
		ids = append(ids, pane.ID)
	}
	if len(ids) == 0 {
		return nil, ErrNoPane
	}
	return ids, nil
}

func boolRank(
	set bool,
) int {
	if set {
		return 1
	}
	return 0
}
