package attachment

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
)

type attachmentService struct {
	storage Storage
}

func (s *attachmentService) Upload(
	req UploadRequest,
) (
	stored promptview.AttachmentView,
	err error,
) {
	if err = threadargument.RequireThread(req.Thread); err == nil && req.ID == "" {
		err = threadargument.ErrUploadRequired
	}
	if err != nil {
		return promptview.AttachmentView{}, fmt.Errorf("thread: upload attachment: %w", err)
	}
	kept, err := s.storage.Upload(req.Thread, req.ID, req.Name, req.Data)
	if err != nil {
		return promptview.AttachmentView{}, fmt.Errorf("thread: upload attachment %s: %w", req.Thread, err)
	}
	return threadmapper.AttachmentView(kept), nil
}

func (s *attachmentService) Get(
	id string,
	fileName string,
) (
	data []byte,
	contentType string,
	err error,
) {
	if err = threadargument.RequireThread(id); err != nil {
		return nil, "", fmt.Errorf("thread: read attachment: %w", err)
	}
	if fileName == "" {
		return nil, "", fmt.Errorf("thread: read attachment: %w", ErrFileRequired)
	}
	data, contentType, err = s.storage.Get(id, fileName)
	if err != nil {
		return nil, "", fmt.Errorf("thread: read attachment %s: %w", id, err)
	}
	return data, contentType, nil
}

func (s *attachmentService) Abort(
	id string,
	uploadID string,
) error {
	if err := threadargument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: abort upload: %w", err)
	}
	if uploadID == "" {
		return fmt.Errorf("thread: abort upload: %w", threadargument.ErrUploadRequired)
	}
	if err := s.storage.Abort(id, uploadID); err != nil {
		return fmt.Errorf("thread: abort upload %s of %s: %w", uploadID, id, err)
	}
	return nil
}

func New(
	storage Storage,
) Attachment {
	return &attachmentService{storage: storage}
}
