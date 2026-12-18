package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func Build(host port.Imports) (
	routes guest.Routes,
	err error,
) {
	calls := &appsession.Session{}
	p := port.NewPorts(host)
	c := flow.NewCore(p, calls)
	s := flow.NewState(p, c)
	w := flow.NewWorktreeFlows(p, c, s)
	r := flow.NewRecordFlows(p, c, s)
	q := flow.NewQueryFlows(p, c, s, calls, w, r)
	return assemble(calls, c, s, w, r, q)
}
