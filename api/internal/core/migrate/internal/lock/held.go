package lock

import (
	"errors"
	"fmt"
	"os"
)

type Held struct {
	file *os.File
}

func (l *Held) Close() error {
	if l.file == nil {
		return nil
	}
	err := errors.Join(unlockFile(l.file), l.file.Close())
	l.file = nil
	if err != nil {
		return fmt.Errorf("migrate: release home lock: %w", err)
	}
	return nil
}
