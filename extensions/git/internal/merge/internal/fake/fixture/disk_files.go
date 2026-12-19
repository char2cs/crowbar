package fixture

import (
	"os"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type diskFiles struct{}

func (diskFiles) Stat(path string) (
	entry cli.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return cli.Entry{}, err
}
