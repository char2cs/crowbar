package pool

import "context"

func (p *Pool) Exclusive(
	ctx context.Context,
	run func(ctx context.Context) error,
) (
	err error,
) {
	if err = p.gate.seal(ctx); err != nil {
		return err
	}
	defer p.gate.open()
	return run(ctx)
}
