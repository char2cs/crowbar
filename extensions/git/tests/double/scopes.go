package double

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/tool/filescope"
)

type Scopes struct {
	Held  filescope.Scope
	Err   error
	Owner string
}

func (s *Scopes) Scope(
	_ string,
	owner string,
	offset int,
	limit int,
) (
	scope filescope.Scope,
	err error,
) {
	s.Owner = owner
	scope = filescope.Scope{Base: s.Held.Base, Outline: s.Held.Outline, Total: len(s.Held.Files)}
	from := min(offset, scope.Total)
	scope.Files = s.Held.Files[from:min(from+limit, scope.Total)]
	return scope, s.Err
}

func (s *Scopes) Outline(
	_ string,
	owner string,
	path string,
) (
	file filescope.FileOutline,
	found bool,
	err error,
) {
	s.Owner = owner
	at := slices.IndexFunc(s.Held.Outline, func(file filescope.FileOutline) bool { return file.Named(path) })
	if at < 0 {
		return filescope.FileOutline{}, false, s.Err
	}
	return s.Held.Outline[at], true, s.Err
}
