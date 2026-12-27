package untracked

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/command"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
)

const (
	namesFailed  = "diff: new files"
	longestBytes = 64 << 10
)

func Names(
	git port.Streams,
	dir string,
	visit func(path string) error,
) error {
	records := output.NewRecords(longestBytes, func(record []byte) error {
		return visit(string(record))
	})
	out, err := git.Stream(dir, records, command.ListFilesOp, command.OthersFlag, command.NotIgnoredFlag, command.NulFlag)
	if err != nil {
		return fmt.Errorf("%s: %w", namesFailed, err)
	}
	return cli.RequireSuccess(namesFailed, out)
}
