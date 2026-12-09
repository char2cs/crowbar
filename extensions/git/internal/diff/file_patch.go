package diff

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const missingPath = "path is required"

func (r *Reader) Patch(
	dir string,
	ref string,
	path string,
	maxLines int,
) (
	patch Patch,
	err error,
) {
	if err = checkRef(ref); err != nil {
		return Patch{}, err
	}
	if path == "" {
		return Patch{}, InvalidError{Reason: missingPath}
	}
	out, err := r.git.Run(dir, diffOp, renameFlag, contextFlag, ref, pathsFollow, literalPathspec+path)
	if err != nil {
		return Patch{}, fmt.Errorf("diff: file patch: %w", err)
	}
	if err = cli.RequireSuccess("diff: file patch", out); err != nil {
		return Patch{}, err
	}
	return windowOf(out.Stdout, maxLines), nil
}
