package diff

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
)

const missingPath = "path is required"

func (r *Reader) Patch(
	dir string,
	ref string,
	path string,
	maxLines int,
) (
	patch hunk.Patch,
	err error,
) {
	if err = arg.CheckRef(ref); err != nil {
		return hunk.Patch{}, err
	}
	if path == "" {
		return hunk.Patch{}, arg.InvalidError{Reason: missingPath}
	}
	out, err := r.git.Run(dir, arg.DiffOp, arg.RenameFlag, arg.ContextFlag, ref, arg.PathsFollow, arg.LiteralPathspec+path)
	if err != nil {
		return hunk.Patch{}, fmt.Errorf("diff: file patch: %w", err)
	}
	if err = cli.RequireSuccess("diff: file patch", out); err != nil {
		return hunk.Patch{}, err
	}
	return hunk.WindowOf(out.Stdout, maxLines), nil
}
