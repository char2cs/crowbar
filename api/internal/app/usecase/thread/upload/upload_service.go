package upload

import (
	"fmt"
	"io"

	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
)

type uploadService struct {
	chunker Chunker
}

func (s *uploadService) Begin(
	id string,
	uploadID string,
	fileName string,
	size int64,
) (
	offset int64,
	err error,
) {
	if err = checkUpload(id, uploadID, fileName); err != nil {
		return 0, fmt.Errorf("thread: begin upload: %w", err)
	}
	offset, err = s.chunker.Begin(id, uploadID, fileName, size)
	if err != nil {
		return 0, fmt.Errorf("thread: begin upload %s of %s: %w", uploadID, id, err)
	}
	return offset, nil
}

func (s *uploadService) Append(
	id string,
	uploadID string,
	offset int64,
	chunk io.Reader,
) (
	next int64,
	err error,
) {
	if err = threadargument.RequireThread(id); err != nil {
		return 0, fmt.Errorf("thread: append upload: %w", err)
	}
	if uploadID == "" {
		return 0, fmt.Errorf("thread: append upload: %w", threadargument.ErrUploadRequired)
	}
	if offset < 0 {
		return 0, fmt.Errorf("thread: append upload: %w", ErrOffsetInvalid)
	}
	next, err = s.chunker.Append(id, uploadID, offset, chunk)
	if err != nil {
		return 0, fmt.Errorf("thread: append upload %s of %s: %w", uploadID, id, err)
	}
	return next, nil
}

func (s *uploadService) Complete(
	id string,
	uploadID string,
	fileName string,
	size int64,
) (
	stored promptview.AttachmentView,
	err error,
) {
	if err = checkUpload(id, uploadID, fileName); err != nil {
		return promptview.AttachmentView{}, fmt.Errorf("thread: complete upload: %w", err)
	}
	kept, err := s.chunker.Complete(id, uploadID, fileName, size)
	if err != nil {
		return promptview.AttachmentView{}, fmt.Errorf("thread: complete upload %s of %s: %w", uploadID, id, err)
	}
	return threadmapper.AttachmentView(kept), nil
}

func checkUpload(
	id string,
	uploadID string,
	fileName string,
) error {
	if err := threadargument.RequireThread(id); err != nil {
		return err
	}
	if uploadID == "" || fileName == "" {
		return threadargument.ErrUploadRequired
	}
	return nil
}

func New(
	chunker Chunker,
) Upload {
	return &uploadService{chunker: chunker}
}
