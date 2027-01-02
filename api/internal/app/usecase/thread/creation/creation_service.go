package creation

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
	modelthreadview "github.com/char2cs/crowbar/api/internal/app/model/threadview"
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
	view modelthreadview.View,
	err error,
) {
	if err = checkCreate(req); err != nil {
		return modelthreadview.View{}, fmt.Errorf("thread: create: %w", err)
	}
	input := createInput(req)
	record, err := s.creator.Create(ctx, input)
	if err != nil {
		return modelthreadview.View{}, fmt.Errorf("thread: create %s: %w", req.ID, err)
	}
	if record.State == string(threadview.Pending) {
		if err = s.submitter.Submit(ctx, input); err != nil {
			return modelthreadview.View{}, fmt.Errorf("thread: create %s: submit: %w", req.ID, err)
		}
	}
	return threadmapper.RecordView(record), nil
}

func createInput(
	req CreateRequest,
) newthread.CreateRequest {
	var footer []newthread.CreateFooter
	for _, entry := range req.Footer {
		footer = append(footer, newthread.CreateFooter(entry))
	}
	return newthread.CreateRequest{
		ID:              req.ID,
		Space:           req.Space,
		Folder:          req.Folder,
		ParentThread:    req.ParentThread,
		Prompt:          req.Prompt,
		PromptID:        req.PromptID,
		Provider:        req.Provider,
		Model:           req.Model,
		Effort:          req.Effort,
		PermissionLevel: req.PermissionLevel,
		Surface:         req.Surface,
		Footer:          footer,
	}
}

func checkCreate(
	req CreateRequest,
) error {
	if req.Space == "" {
		return threadargument.ErrSpaceRequired
	}
	if _, err := uuid.Parse(req.ID); err != nil {
		return threadargument.ErrIDInvalid
	}
	if req.PromptID != "" && uuid.Validate(req.PromptID) != nil {
		return threadargument.ErrPromptIDInvalid
	}
	return threadargument.CheckSurface(req.Surface)
}

func New(
	creator Creator,
	submitter Submitter,
) Creation {
	return &creationService{creator: creator, submitter: submitter}
}
