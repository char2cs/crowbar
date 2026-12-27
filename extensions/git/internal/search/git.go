package search

import (
	"io"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Git interface {
	Stream(
		dir string,
		out io.Writer,
		args ...string,
	) (cli.Result, error)
}
