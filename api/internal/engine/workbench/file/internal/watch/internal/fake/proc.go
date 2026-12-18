package fake

import "context"

type Proc struct{ Stops int }

func (p *Proc) Start(
	context.Context,
) error {
	return nil
}

func (p *Proc) Stop() { p.Stops++ }
