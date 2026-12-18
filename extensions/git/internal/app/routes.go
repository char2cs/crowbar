package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const firstMigration uint32 = 0

func assemble(
	calls *session,
	c core,
	s state,
	w worktreeFlows,
	r recordFlows,
	q queryFlows,
) (
	routes guest.Routes,
	err error,
) {
	integrateActions, integrateRetry := w.integrate.Actions()
	retry := newRetryRoutes(w.provision.Retry, route.ActionFunc(integrateRetry), r.discard.Retry)
	actions, err := union(
		"action",
		w.branchimport.Actions(),
		w.provision.Actions(),
		w.branchout.Actions(),
		integrateActions,
		r.discard.Actions(),
		r.repoimport.Actions(),
		r.review.Actions(),
		s.lock.Actions(),
		q.change.Actions(),
		q.identities.Actions(),
		c.diff.Actions(q.refs, c.sides),
		c.search.Actions(q.refs),
		q.tool.Actions(),
		map[string]route.ActionFunc{ActionRetry: retry.Retry},
	)
	if err != nil {
		return guest.Routes{}, err
	}
	events, err := union("event", s.folder.Events(), r.schedule.Events(), w.branchout.Events())
	if err != nil {
		return guest.Routes{}, err
	}
	return guest.Routes{
		Actions:    entering(calls, actions, enteringAction),
		Tools:      entering(calls, q.tool.Tools(), enteringTool),
		Events:     entering(calls, events, enteringEvent),
		Slots:      entering(calls, w.provision.Slots(), enteringSlot),
		Migrations: map[uint32]route.MigrateFunc{firstMigration: r.migrate.Run},
	}, nil
}
