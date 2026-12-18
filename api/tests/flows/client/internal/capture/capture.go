package capture

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	captureFlags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	captureMode  = 0o600
	newline      = '\n'
)

type Capture struct {
	file *os.File
}

func OpenCapture(
	path string,
) (
	capture *Capture,
	err error,
) {
	file, err := os.OpenFile(filepath.Clean(path), captureFlags, captureMode)
	if err != nil {
		return nil, fmt.Errorf("open capture: %w", err)
	}
	return &Capture{file: file}, nil
}

func (c *Capture) Record(
	line []byte,
) error {
	if _, err := c.file.Write(append(append([]byte{}, line...), newline)); err != nil {
		return fmt.Errorf("record capture: %w", err)
	}
	return nil
}

func (c *Capture) Close() error {
	if err := c.file.Close(); err != nil {
		return fmt.Errorf("close capture: %w", err)
	}
	return nil
}
