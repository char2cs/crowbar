package keep

import (
	"errors"
	"fmt"
	"os"
)

var ErrFull = errors.New("keep: over the limit")

type capped struct {
	file  *os.File
	limit int64
	size  int64
}

func (c *capped) Write(
	data []byte,
) (
	written int,
	err error,
) {
	fits := int(min(int64(len(data)), c.limit-c.size))
	written, err = c.file.Write(data[:fits])
	c.size += int64(written)
	if err != nil {
		return written, fmt.Errorf("keep: write: %w", err)
	}
	if fits < len(data) {
		return written, ErrFull
	}
	return written, nil
}

func (c *capped) close() (err error) {
	if err = c.file.Close(); err != nil {
		return fmt.Errorf("keep: close: %w", err)
	}
	return nil
}
