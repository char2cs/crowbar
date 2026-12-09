package guest

import "errors"

type Router struct {
	routes Routes
}

func NewRouter(routes Routes) *Router {
	return &Router{routes: routes}
}

func (r *Router) Action(
	id string,
	call Call,
	values string,
) (
	result ActionResult,
	err error,
) {
	handler, found := r.routes.Actions[id]
	if !found {
		return ActionResult{}, unknown("action", id)
	}
	return handler(call, values)
}

func (r *Router) Tool(
	name string,
	call Call,
	args string,
) (
	outcome ToolOutcome,
	err error,
) {
	handler, found := r.routes.Tools[name]
	if !found {
		return ToolOutcome{}, unknown("tool", name)
	}
	return handler(call, args)
}

func (r *Router) Event(
	call Call,
	event Event,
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

func (r *Router) Slot(
	surface string,
	calls []Call,
) (items [][]SlotItem) {
	items = make([][]SlotItem, len(calls))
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

func (r *Router) Serve(
	key ServeKey,
	call Call,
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

func (r *Router) Migrate(from uint32) error {
	migration, found := r.routes.Migrations[from]
	if !found {
		return nil
	}
	return migration()
}

func needsApproval(err error) bool {
	var guestErr Error
	return errors.As(err, &guestErr) && guestErr.Kind == KindNeedsApproval
}

func unknown(
	kind string,
	id string,
) Error {
	return Invalid("unknown " + kind + ": " + id)
}
