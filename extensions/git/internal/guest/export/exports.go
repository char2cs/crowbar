package export

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"

	witguest "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
)

type exports struct {
	router *guest.Router
}

func (e exports) activate(witguest.Context) cm.Result[string, struct{}, string] {
	return cm.OK[cm.Result[string, struct{}, string]](struct{}{})
}

func (e exports) deactivate() {}

func (e exports) migrate(fromVersion uint32) cm.Result[string, struct{}, string] {
	if err := e.router.Migrate(fromVersion); err != nil {
		return cm.Err[cm.Result[string, struct{}, string]](err.Error())
	}
	return cm.OK[cm.Result[string, struct{}, string]](struct{}{})
}

func (e exports) onEvent(
	id string,
	name string,
	payload witguest.JSON,
	context witguest.Context,
) cm.Result[witguest.Error, struct{}, witguest.Error] {
	event := invocation.Event{ID: id, Name: name, Payload: string(payload)}
	if err := e.router.Event(decodeCall(context), event); err != nil {
		return cm.Err[cm.Result[witguest.Error, struct{}, witguest.Error]](encodeError(err))
	}
	return cm.OK[cm.Result[witguest.Error, struct{}, witguest.Error]](struct{}{})
}

func (e exports) slot(
	surface string,
	contexts cm.List[witguest.Context],
) cm.List[cm.List[witguest.SlotItem]] {
	return encodeSlots(e.router.Slot(surface, decodeCalls(contexts)))
}

func (e exports) action(
	id string,
	context witguest.Context,
	values witguest.JSON,
) cm.Result[witguest.ActionResultShape, witguest.ActionResult, witguest.Error] {
	type result = cm.Result[witguest.ActionResultShape, witguest.ActionResult, witguest.Error]
	acted, err := e.router.Action(id, decodeCall(context), string(values))
	if err != nil {
		return cm.Err[result](encodeError(err))
	}
	return cm.OK[result](encodeActionResult(acted))
}

func (e exports) mcpCall(
	name string,
	args witguest.JSON,
	context witguest.Context,
) cm.Result[witguest.ToolOutcomeShape, witguest.ToolOutcome, witguest.Error] {
	type result = cm.Result[witguest.ToolOutcomeShape, witguest.ToolOutcome, witguest.Error]
	outcome, err := e.router.Tool(name, decodeCall(context), string(args))
	if err != nil {
		return cm.Err[result](encodeError(err))
	}
	return cm.OK[result](encodeToolOutcome(outcome))
}

func (e exports) serve(
	iface string,
	function string,
	args witguest.JSON,
	context witguest.Context,
) cm.Result[witguest.ErrorShape, witguest.JSON, witguest.Error] {
	type result = cm.Result[witguest.ErrorShape, witguest.JSON, witguest.Error]
	key := slot.ServeKey{Interface: iface, Function: function}
	value, err := e.router.Serve(key, decodeCall(context), string(args))
	if err != nil {
		return cm.Err[result](encodeError(err))
	}
	return cm.OK[result](witguest.JSON(value))
}
