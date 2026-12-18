package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func Build(host Imports) (
	routes guest.Routes,
	err error,
) {
	calls := &session{}
	p := newPorts(host)
	c := newCore(p, calls)
	s := newState(p, c)
	w := newWorktreeFlows(p, c, s)
	r := newRecordFlows(p, c, s)
	q := newQueryFlows(p, c, s, calls, w, r)
	return assemble(calls, c, s, w, r, q)
}
