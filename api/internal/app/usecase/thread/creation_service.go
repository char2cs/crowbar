package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type creationService struct {
	creator Creator
}

func (s *creationService) Create(
	ctx context.Context,
	req newthread.CreateRequest,
) (
	thread agent.Thread,
	err error,
) {
	if err = checkCreate(req); err != nil {
		return agent.Thread{}, fmt.Errorf("thread: create: %w", err)
	}
	thread, err = s.creator.Create(ctx, req)
	if err != nil {
		return agent.Thread{}, fmt.Errorf("thread: create %s: %w", req.ID, err)
	}
	return thread, nil
}
