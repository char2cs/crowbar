package port

import (
	"io"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Streams interface {
	Git
	Stream(
		dir string,
		out io.Writer,
		args ...string,
	) (cli.Result, error)
}
