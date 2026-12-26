package view

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

const (
	opPaneQuery = "pane.query"
	opPaneEval  = "pane.eval"
	fieldPane   = "pane"
	fieldLabel  = "label"
	fieldScript = "script"
	noElements  = "[]"
	unanswered  = "the pane's page did not answer"
)

var ErrNoPane = observe.ErrNoPane

type Panes struct {
	driver wire.Caller
	pane   string
}

func NewPanes(
	driver wire.Caller,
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
	_, elements, err = p.locate(ctx, label)
	if err != nil {
		return "", fmt.Errorf("query pane %q: %w", label, err)
	}
	return elements, nil
}

func (p Panes) Eval(
	ctx context.Context,
	label string,
	script string,
) (
	value string,
	err error,
) {
	pane, elements, err := p.locate(ctx, label)
	if err == nil && elements == noElements {
		err = ErrNoPane
	}
	if err != nil {
		return "", fmt.Errorf("eval in pane %q: %w", label, err)
	}
	reply, err := p.driver.Call(ctx, opPaneEval, map[string]any{fieldPane: pane, fieldScript: script})
	if err != nil {
		return "", fmt.Errorf("eval in pane %q: %w", label, notThereYet(err))
	}
	return reply.Value, nil
}

func (p Panes) locate(
	ctx context.Context,
	label string,
) (
	pane string,
	elements string,
	err error,
) {
	candidates, err := p.candidates(ctx)
	if err != nil {
		return "", "", err
	}
	for _, candidate := range candidates {
		reply, callErr := p.driver.Call(ctx, opPaneQuery, map[string]any{fieldPane: candidate, fieldLabel: label})
		if callErr != nil {
			err = errors.Join(err, notThereYet(callErr))
			continue
		}
		elements = string(reply.Elements)
		if elements != noElements {
			return candidate, elements, nil
		}
	}
	if err != nil {
		return "", "", err
	}
	return "", noElements, nil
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
	var rest []string
	for _, pane := range reply.Panes {
		if pane.Focused {
			ids = append(ids, pane.ID)
			continue
		}
		rest = append(rest, pane.ID)
	}
	ids = append(ids, rest...)
	if len(ids) == 0 {
		return nil, ErrNoPane
	}
	return ids, nil
}

func notThereYet(
	err error,
) error {
	var refused *wire.RefusedError
	if errors.As(err, &refused) && refused.Message == unanswered {
		return errors.Join(ErrNoPane, err)
	}
	return err
}
