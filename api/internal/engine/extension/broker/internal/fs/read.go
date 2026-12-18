package fs

import (
	"errors"
	"fmt"
	"io"
	"os"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

func (files *Files) Read(
	scope brokermodel.Scope,
	path string,
	offset int64,
	length int64,
) (
	data []byte,
	err error,
) {
	if offset < 0 || length < 0 {
		return nil, rejection.ErrInvalidRange
	}
	if length > brokermodel.MaxReadLength {
		return nil, rejection.ErrReadTooLarge
	}
	err = files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		data, err = readAt(root, rel, offset, length)
		return err
	})
	return data, err
}

func readAt(
	root *os.Root,
	rel string,
	offset int64,
	length int64,
) (
	data []byte,
	err error,
) {
	file, err := root.Open(rel)
	if err != nil {
		return nil, fmt.Errorf("fs: read: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	buffer := make([]byte, length)
	count, err := file.ReadAt(buffer, offset)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("fs: read: %w", err)
	}
	return buffer[:count], nil
}
