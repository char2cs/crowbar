package status

import "strings"

const revParseOp = "rev-parse"

func (r *Reader) RevParse(
	dir string,
	rev string,
) (
	commit string,
	err error,
) {
	out, err := r.git.Run(dir, revParseOp, "--verify", "--quiet", rev)
	if err != nil {
		return "", err
	}
	if err := requireSuccess(revParseOp, out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Stdout), nil
}
