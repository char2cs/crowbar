package fixture

import (
	"os"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
)

type diskFiles struct{}

func (diskFiles) Stat(path string) (
	entry file.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return file.Entry{}, err
}
