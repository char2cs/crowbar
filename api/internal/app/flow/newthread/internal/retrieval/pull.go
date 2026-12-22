package retrieval

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
)

type pull struct {
	footers Footers
}

func New(
	footers Footers,
) Puller {
	return &pull{footers: footers}
}

func (p *pull) Entry(
	ctx context.Context,
	in input.Retrieval,
) (
	entry request.Footer,
	err error,
) {
	answer, err := p.footers.Footer(ctx, in)
	if err != nil {
		return request.Footer{}, fmt.Errorf("newthread: pull footer of %s: %w", in.Ext, err)
	}
	if answer.Submit == "" {
		return request.Footer{}, fmt.Errorf("newthread: pull footer of %s: %w", in.Ext, ErrNoFooter)
	}
	values, err := json.Marshal(defaultsOf(answer.Fields))
	if err != nil {
		return request.Footer{}, fmt.Errorf("newthread: pull footer of %s: defaults: %w", in.Ext, err)
	}
	return request.Footer{Ext: in.Ext, Submit: answer.Submit, Values: values}, nil
}

func defaultsOf(
	fields []request.Field,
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
