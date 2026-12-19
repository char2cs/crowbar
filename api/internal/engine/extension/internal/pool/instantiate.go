package pool

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
)

const openFailure = "pool: open instance: %w"

func (p *Pool) instantiate(
	ctx context.Context,
	m *member,
) (
	opened *member,
	err error,
) {
	instance, err := p.opener.Open(ctx)
	if err != nil {
		p.forget(m)
		if errors.Is(err, memory.ErrUnavailable) {
			return nil, memoryExhausted()
		}
		return nil, fmt.Errorf(openFailure, err)
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, errors.Join(closed(), instance.Close(ctx))
	}
	m.instance = instance
	p.mu.Unlock()
	return m, nil
}
