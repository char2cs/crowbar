//go:build testhooks

package proxy

import "strings"

const (
	pathSplitter = "/"
	placeholder  = "{"
)

type faultRule struct {
	method    string
	segments  []string
	status    int
	remaining int
}

func (r *faultRule) matches(
	method string,
	path string,
) bool {
	segments := strings.Split(path, pathSplitter)
	sameShape := r.method == method && len(r.segments) == len(segments)
	if r.remaining < 1 || !sameShape {
		return false
	}
	for index, want := range r.segments {
		if !strings.HasPrefix(want, placeholder) && want != segments[index] {
			return false
		}
	}
	return true
}
