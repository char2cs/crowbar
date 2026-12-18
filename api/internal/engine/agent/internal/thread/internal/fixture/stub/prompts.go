package stub

import (
	"context"
)

type Prompts struct {
	Delivered map[string]string
	Err       error
}

func (p *Prompts) Deliver(
	_ context.Context,
	id string,
	prompt string,
) error {
	if p.Err != nil {
		return p.Err
	}
	p.Delivered[id] = prompt
	return nil
}
