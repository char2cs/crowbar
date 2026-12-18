package backup

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/disk"
)

const headroom = 64 << 20

var errInsufficientDisk = errors.New("migrate: not enough free disk space for the state backup")

func Room(
	root string,
	size int64,
	free disk.FreeBytesFunc,
) (
	uint64,
	error,
) {
	available, err := free(root)
	if err != nil {
		return 0, fmt.Errorf("migrate: backup: probe free space under %s: %w", root, err)
	}
	needed := roomFor(size)
	if available < needed {
		return 0, fmt.Errorf("%w: %d bytes needed, %d free under %s", errInsufficientDisk, needed, available, root)
	}
	return available, nil
}

func roomFor(
	size int64,
) uint64 {
	return nonNegative(size) + headroom
}

func nonNegative(
	n int64,
) uint64 {
	if n < 0 {
		return 0
	}
	return uint64(n)
}
