package extension

import "context"

type BootPass struct {
	extension *Extension
}

func NewBootPass(
	extension *Extension,
) *BootPass {
	return &BootPass{extension: extension}
}

func (p *BootPass) Run(
	ctx context.Context,
) error {
	_, err := p.extension.Boot(ctx)
	return err
}
