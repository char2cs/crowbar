package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/model"
)

type creationService struct {
	creator Creator
}

func (s *creationService) Create(
	ctx context.Context,
	req CreateRequest,
) (
	view model.ThreadView,
	err error,
) {
	if err = checkCreate(req); err != nil {
		return model.ThreadView{}, fmt.Errorf("thread: create: %w", err)
	}
	record, err := s.creator.Create(ctx, createInput(req))
	if err != nil {
		return model.ThreadView{}, fmt.Errorf("thread: create %s: %w", req.ID, err)
	}
	return recordView(record), nil
}

func createInput(
	req CreateRequest,
) newthread.CreateRequest {
	var footer []newthread.CreateFooter
	for _, entry := range req.Footer {
		footer = append(footer, newthread.CreateFooter(entry))
	}
	return newthread.CreateRequest{
		ID:           req.ID,
		Space:        req.Space,
		Folder:       req.Folder,
		ParentThread: req.ParentThread,
		Prompt:       req.Prompt,
		Provider:     req.Provider,
		Surface:      req.Surface,
		Footer:       footer,
	}
}
