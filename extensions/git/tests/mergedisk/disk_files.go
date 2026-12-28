package mergedisk

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
)

type diskFiles func(path string) (
	entry port.Entry,
	err error,
)

func (f diskFiles) Stat(path string) (
	entry port.Entry,
	err error,
) {
	return f(path)
}

func (diskFiles) Read(
	path string,
	_ uint64,
	_ uint32,
) (
	data []byte,
	err error,
) {
	return fs.ReadFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
}

func osStat(path string) (
	entry port.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return port.Entry{}, err
}
