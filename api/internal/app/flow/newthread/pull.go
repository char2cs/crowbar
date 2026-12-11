package newthread

import (
	"context"
	"encoding/json"
	"fmt"
)

type Pull struct {
	footers PullFooters
}

func NewPull(
	footers PullFooters,
) *Pull {
	return &Pull{footers: footers}
}

func (p *Pull) Entry(
	ctx context.Context,
	in PullInput,
) (
	entry CreateFooter,
	err error,
) {
	answer, err := p.footers.Footer(ctx, in)
	if err != nil {
		return CreateFooter{}, fmt.Errorf("newthread: pull footer of %s: %w", in.Ext, err)
	}
	if answer.Submit == "" {
		return CreateFooter{}, fmt.Errorf("newthread: pull footer of %s: %w", in.Ext, ErrNoFooter)
	}
	values, err := json.Marshal(defaultsOf(answer.Fields))
	if err != nil {
		return CreateFooter{}, fmt.Errorf("newthread: pull footer of %s: defaults: %w", in.Ext, err)
	}
	return CreateFooter{Ext: in.Ext, Submit: answer.Submit, Values: values}, nil
}

func defaultsOf(
	fields []PullField,
) (
	defaults map[string]string,
) {
	defaults = make(map[string]string, len(fields))
	for _, field := range fields {
		if field.Default != nil {
			defaults[field.ID] = *field.Default
		}
	}
	return defaults
}
