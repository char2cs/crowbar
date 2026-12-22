package guest

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
)

type routeTable struct {
	routes Routes
}

func NewRouter(routes Routes) Router {
	return &routeTable{routes: routes}
}

func (r *routeTable) Action(
	id string,
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	handler, found := r.routes.Actions[id]
	if !found {
		return answer.ActionResult{}, unknown("action", id)
	}
	return handler(call, values)
}

func (r *routeTable) Tool(
	name string,
	call invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	handler, found := r.routes.Tools[name]
	if !found {
		return answer.ToolOutcome{}, unknown("tool", name)
	}
	return handler(call, args)
}

func (r *routeTable) Event(
	call invocation.Call,
	event invocation.Event,
) error {
	handler, found := r.routes.Events[event.Name]
	if !found {
		return unknown("event", event.Name)
	}
	err := handler(call, event)
	if needsApproval(err) {
		return nil
	}
	return err
}

func (r *routeTable) Slot(
	surface string,
	calls []invocation.Call,
) (items [][]slot.Item) {
	items = make([][]slot.Item, len(calls))
	handler, found := r.routes.Slots[surface]
	if !found {
		return items
	}
	for index, call := range calls {
		contributed, err := handler(call)
		if err != nil {
			continue
		}
		items[index] = contributed
	}
	return items
}

func (r *routeTable) Serve(
	key slot.ServeKey,
	call invocation.Call,
	args string,
) (
	value string,
	err error,
) {
	handler, found := r.routes.Serves[key]
	if !found {
		return "", unknown("serve", key.Interface+"."+key.Function)
	}
	return handler(call, args)
}

func (r *routeTable) Migrate(from uint32) error {
	migration, found := r.routes.Migrations[from]
	if !found {
		return nil
	}
	return migration()
}

func needsApproval(err error) bool {
	var guestErr problem.Error
	return errors.As(err, &guestErr) && guestErr.Kind == problem.KindNeedsApproval
}

func unknown(
	kind string,
	id string,
) problem.Error {
	return problem.Invalid("unknown " + kind + ": " + id)
}
