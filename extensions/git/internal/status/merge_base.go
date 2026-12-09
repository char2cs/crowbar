package status

import "strings"

func (r *Reader) MergeBase(
	dir string,
	a string,
	b string,
) (
	commit string,
	err error,
) {
	out, err := r.git.Run(dir, mergeBaseOp, a, b)
	if err != nil {
		return "", err
	}
	if err := requireSuccess(mergeBaseOp, out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Stdout), nil
}
