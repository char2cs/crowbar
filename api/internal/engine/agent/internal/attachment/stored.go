package attachment

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"
)

func (s *Service) Upload(
	threadID string,
	uploadID string,
	originalName string,
	data []byte,
) (
	StoredAttachment,
	error,
) {
	if len(data) > MaxBytes {
		return StoredAttachment{}, fmt.Errorf("attachment: upload: %w", ErrTooLarge)
	}
	size := int64(len(data))
	if originalName == "" {
		originalName = SyntheticName(contentType(data), func() string {
			return time.Now().UTC().Format(syntheticTimeLayout)
		})
	}
	if _, err := s.Begin(threadID, uploadID, originalName, size); err != nil {
		return StoredAttachment{}, fmt.Errorf("attachment: upload: %w", err)
	}
	_, err := s.Append(threadID, uploadID, 0, bytes.NewReader(data))
	if err != nil && !errors.Is(err, ErrNotFound) {
		return StoredAttachment{}, fmt.Errorf("attachment: upload: %w", err)
	}
	stored, err := s.Complete(threadID, uploadID, originalName, size)
	if err != nil {
		return StoredAttachment{}, fmt.Errorf("attachment: upload: %w", err)
	}
	return stored, nil
}

func (s *Service) Get(
	threadID string,
	fileName string,
) (
	data []byte,
	detected string,
	err error,
) {
	if fileName == "" || fileName != filepath.Base(fileName) {
		return nil, "", ErrNotFound
	}
	root, err := s.openRoot(threadID)
	if err != nil {
		return nil, "", err
	}
	defer closeRoot(root, &err)
	info, err := root.Stat(fileName)
	if err != nil || info.Size() > MaxBytes {
		return nil, "", ErrNotFound
	}
	f, err := root.Open(fileName)
	if err != nil {
		return nil, "", ErrNotFound
	}
	data, err = io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if closeErr := f.Close(); closeErr != nil {
		return nil, "", fmt.Errorf("attachment: close %s: %w", fileName, closeErr)
	}
	if err != nil || int64(len(data)) > MaxBytes {
		return nil, "", ErrNotFound
	}
	return data, contentType(data), nil
}
