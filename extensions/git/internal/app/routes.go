package app

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/guest"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/route"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

const (
	firstMigration         uint32 = 0
	eventSpaceOpened              = "space.opened"
	eventExtensionActive          = "extension.activated"
	eventPermissionGranted        = "permission.granted"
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

func refreshing(
	change route.ActionFunc,
	refresh func(
		space string,
		key string,
	) error,
) route.ActionFunc {
	return func(
		call invocation.Call,
		values string,
	) (
		result answer.ActionResult,
		err error,
	) {
		if result, err = change(call, values); err != nil {
			return result, err
		}
		if err = refresh(call.SpaceID, call.FolderKey); err != nil {
			return answer.ActionResult{}, fmt.Errorf("app: refresh %s: %w", call.FolderKey, err)
		}
		return result, nil
	}
}

func checked(
	handle route.EventFunc,
	tools toolcheck.Checker,
) route.EventFunc {
	return func(
		call invocation.Call,
		event invocation.Event,
	) error {
		err := handle(call, event)
		tools.Publish(call.SpaceRoot)
		return err
	}
}

func assemble(
	calls appsession.Session,
	c flow.Core,
	s flow.State,
	w flow.WorktreeFlows,
	r flow.RecordFlows,
	q flow.QueryFlows,
	tools toolcheck.Checker,
	warn func(string),
	replay func(string) error,
	hostingServes map[slot.ServeKey]route.ServeFunc,
	checkoutServes map[slot.ServeKey]route.ServeFunc,
) (
	routes guest.Routes,
	err error,
) {
	integrateActions, integrateRetry := w.Integrate.Actions()
	retry := appsession.NewRetryRoutes(w.Provision.Retry, integrateRetry, r.Discard.Retry)
	lockActions := s.Lock.Actions()
	for _, id := range []string{keeper.ActionLock, keeper.ActionUnlock} {
		lockActions[id] = refreshing(lockActions[id], s.Folder.Refresh)
	}
	actions, err := appsession.Union(
		"action",
		w.Branchimport.Actions(),
		w.Provision.Actions(),
		w.Branchout.Actions(),
		integrateActions,
		r.Discard.Actions(),
		r.Repoimport.Actions(),
		r.Review.Actions(),
		lockActions,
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
	for _, name := range []string{eventSpaceOpened, eventExtensionActive, eventPermissionGranted} {
		folderEvents[name] = checked(folderEvents[name], tools)
	}
	folderEvents[eventSpaceOpened] = opened(folderEvents[eventSpaceOpened], r.Schedule.SpaceOpened)
	folderEvents[eventSpaceOpened] = opened(folderEvents[eventSpaceOpened], replay)
	folderEvents[eventExtensionActive] = opened(folderEvents[eventExtensionActive], replay)
	events, err := appsession.Union("event", folderEvents, r.Schedule.Events(), w.Branchout.Events())
	if err != nil {
		return guest.Routes{}, err
	}
	serves, err := appsession.Union("serve", hostingServes, checkoutServes)
	if err != nil {
		return guest.Routes{}, err
	}
	return guest.Routes{
		Actions:    appsession.Entering(calls, appsession.Explaining(warn, actions), appsession.EnteringAction),
		Tools:      appsession.Entering(calls, q.Tool.Tools(), appsession.EnteringTool),
		Events:     appsession.Entering(calls, events, appsession.EnteringEvent),
		Slots:      appsession.Entering(calls, w.Provision.Slots(), appsession.EnteringSlot),
		Serves:     appsession.Entering(calls, serves, appsession.EnteringServe),
		Migrations: map[uint32]route.MigrateFunc{firstMigration: r.Migrate.Run},
	}, nil
}
