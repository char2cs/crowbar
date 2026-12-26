package hometree

import (
	"fmt"
	"io/fs"
)

func Unsupported(
	path string,
	mode fs.FileMode,
) error {
	return fmt.Errorf("migrate: backup: %s: unsupported %s, a backup holds only regular files and directories", path, entryKind(mode))
}

func entryKind(
	mode fs.FileMode,
) string {
	switch {
	case mode&fs.ModeSymlink != 0:
		return "symlink"
	case mode&fs.ModeSocket != 0:
		return "socket"
	case mode&fs.ModeDevice != 0:
		return "device"
	case mode&fs.ModeNamedPipe != 0:
		return "named pipe"
	default:
		return "irregular file"
	}
}
