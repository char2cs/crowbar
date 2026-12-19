package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

type creationService struct {
	creator   Creator
	submitter Submitter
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
	input := createInput(req)
	record, err := s.creator.Create(ctx, input)
	if err != nil {
		return model.ThreadView{}, fmt.Errorf("thread: create %s: %w", req.ID, err)
	}
	if record.State == string(threadview.Pending) {
		if err = s.submitter.Submit(ctx, input); err != nil {
			return model.ThreadView{}, fmt.Errorf("thread: create %s: submit: %w", req.ID, err)
		}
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
