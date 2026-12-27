package untracked

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
)

const patchFailed = "diff: new file patch"

func Patch(
	git port.Streams,
	patch Target,
	dir string,
	path string,
) error {
	listed, err := git.Run(dir, arg.ListFilesOp, arg.OthersFlag, arg.NotIgnoredFlag, arg.NulFlag, arg.PathsFollow, arg.LiteralPathspec+path)
	if err != nil {
		return fmt.Errorf("%s: %w", patchFailed, err)
	}
	if err = cli.RequireSuccess(patchFailed, listed); err != nil {
		return err
	}
	if listed.Stdout == "" {
		return nil
	}
	out, err := git.Stream(dir, patch, arg.DiffOp, arg.NoIndexFlag, arg.ContextFlag, arg.PathsFollow, arg.EmptySide, path)
	if err != nil {
		return fmt.Errorf("%s: %w", patchFailed, err)
	}
	if !patch.Started() {
		return &cli.GitError{Op: patchFailed, ExitCode: out.ExitCode, Message: strings.TrimSpace(out.Stderr)}
	}
	return nil
}
