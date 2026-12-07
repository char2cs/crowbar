package watch

import (
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const debounceDuration = 100 * time.Millisecond

var ErrAlreadyStarted = errors.New("watch: already started")

func failStart(
	reason error,
	be backend,
) error {
	if err := be.close(); err != nil {
		return errors.Join(reason, err)
	}
	return reason
}

func isUnder(
	path string,
	root string,
) bool {
	if path == root {
		return true
	}
	return strings.HasPrefix(path, root+string(filepath.Separator))
}

func classifyChange(
	o op,
) domain.FileChangeType {
	if o&opCreate != 0 {
		return domain.FileChangeCreated
	}
	if o&opRemove != 0 {
		return domain.FileChangeDeleted
	}
	if o&opRename != 0 {
		return domain.FileChangeRenamed
	}
	return domain.FileChangeModified
}
