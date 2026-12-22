package app

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const (
	firstMigration   uint32 = 0
	eventSpaceOpened        = "space.opened"
)

func opened(
	reopen route.EventFunc,
	fastForward func(string) error,
) route.EventFunc {
	return func(
		call invocation.Call,
		event invocation.Event,
	) error {
		return errors.Join(reopen(call, event), fastForward(call.SpaceID))
	}
}

func assemble(
	calls *appsession.Session,
	c flow.Core,
	s flow.State,
	w flow.WorktreeFlows,
	r flow.RecordFlows,
	q flow.QueryFlows,
) (
	routes guest.Routes,
	err error,
) {
	integrateActions, integrateRetry := w.Integrate.Actions()
	retry := appsession.NewRetryRoutes(w.Provision.Retry, route.ActionFunc(integrateRetry), r.Discard.Retry)
	actions, err := appsession.Union(
		"action",
		w.Branchimport.Actions(),
		w.Provision.Actions(),
		w.Branchout.Actions(),
		integrateActions,
		r.Discard.Actions(),
		r.Repoimport.Actions(),
		r.Review.Actions(),
		s.Lock.Actions(),
		q.Change.Actions(),
		q.Identities.Actions(),
		c.Diff.Actions(q.Refs, c.Sides),
		c.Search.Actions(q.Refs),
		q.Tool.Actions(),
		map[string]route.ActionFunc{appsession.ActionRetry: retry},
	)
	if err != nil {
		return guest.Routes{}, err
	}
	folderEvents := s.Folder.Events()
	folderEvents[eventSpaceOpened] = opened(folderEvents[eventSpaceOpened], r.Schedule.SpaceOpened)
	events, err := appsession.Union("event", folderEvents, r.Schedule.Events(), w.Branchout.Events())
	if err != nil {
		return guest.Routes{}, err
	}
	return guest.Routes{
		Actions:    appsession.Entering(calls, actions, appsession.EnteringAction),
		Tools:      appsession.Entering(calls, q.Tool.Tools(), appsession.EnteringTool),
		Events:     appsession.Entering(calls, events, appsession.EnteringEvent),
		Slots:      appsession.Entering(calls, w.Provision.Slots(), appsession.EnteringSlot),
		Migrations: map[uint32]route.MigrateFunc{firstMigration: r.Migrate.Run},
	}, nil
}
