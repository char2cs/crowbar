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
	out, err := r.git.Run(dir, mergeBaseArgs, a, b)
	if err != nil {
		return "", err
	}
	if err := requireSuccess(mergeBaseArgs, out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Stdout), nil
}
