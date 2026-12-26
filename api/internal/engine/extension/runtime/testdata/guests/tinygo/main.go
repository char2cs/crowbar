package main

import (
	"os"
	"time"

	"go.bytecodealliance.org/cm"

	"crowbar.invalid/tinyguest/gen/crowbar/extension/folders"
	"crowbar.invalid/tinyguest/gen/crowbar/extension/fs"
	"crowbar.invalid/tinyguest/gen/crowbar/extension/guest"
	"crowbar.invalid/tinyguest/gen/crowbar/extension/types"
)

const (
	emptyJSON    = "null"
	probePath    = "/probe"
	sleepFor     = 150 * time.Millisecond
	probeDenied  = "denied"
	probeOpened  = "opened"
	sleptMessage = "slept"
)

var _ = register()

func register() bool {
	guest.Exports.Activate = activate
	guest.Exports.Deactivate = deactivate
	guest.Exports.Migrate = migrate
	guest.Exports.OnEvent = onEvent
	guest.Exports.Slot = slot
	guest.Exports.Action = action
	guest.Exports.McpCall = mcpCall
	guest.Exports.Serve = serve
	return true
}

func activate(
	guest.Context,
) (
	result cm.Result[string, struct{}, string],
) {
	return result
}

func deactivate() {}

func migrate(
	uint32,
) (
	result cm.Result[string, struct{}, string],
) {
	return result
}

func onEvent(
	string,
	string,
	guest.JSON,
	guest.Context,
) (
	result cm.Result[guest.Error, struct{}, guest.Error],
) {
	return result
}

func slot(
	_ string,
	ctxs cm.List[guest.Context],
) (
	result cm.List[cm.List[guest.SlotItem]],
) {
	return cm.ToList(make([]cm.List[guest.SlotItem], ctxs.Len()))
}

func mcpCall(
	name string,
	_ guest.JSON,
	_ guest.Context,
) (
	result cm.Result[guest.ToolOutcomeShape, guest.ToolOutcome, guest.Error],
) {
	result.SetOK(types.ToolOutcomeDone(types.ToolResult{Text: name}))
	return result
}

func serve(
	string,
	string,
	guest.JSON,
	guest.Context,
) (
	result cm.Result[guest.ErrorShape, guest.JSON, guest.Error],
) {
	result.SetOK(guest.JSON(emptyJSON))
	return result
}

func action(
	id string,
	ctx guest.Context,
	values guest.JSON,
) (
	result cm.Result[guest.ActionResultShape, guest.ActionResult, guest.Error],
) {
	switch id {
	case "denied":
		return finish(probePermission())
	case "sleep":
		time.Sleep(sleepFor)
		return finish(sleptMessage, nil)
	case "fs-probe":
		return finish(probeFilesystem(), nil)
	case "allocate":
		return finish(allocate(ctx, string(values)))
	default:
		return finish(id, nil)
	}
}

func finish(
	value string,
	failure *guest.Error,
) (
	result cm.Result[guest.ActionResultShape, guest.ActionResult, guest.Error],
) {
	if failure != nil {
		result.SetErr(*failure)
		return result
	}
	result.SetOK(guest.ActionResult{Value: guest.JSON(value)})
	return result
}

func probePermission() (
	value string,
	failure *guest.Error,
) {
	read := fs.Read(probePath, 0, 1)
	return emptyJSON, read.Err()
}

func probeFilesystem() string {
	if _, err := os.ReadFile(probePath); err != nil {
		return probeDenied
	}
	return probeOpened
}

func allocate(
	ctx guest.Context,
	hint string,
) (
	value string,
	failure *guest.Error,
) {
	path := folders.AllocatePath(ctx.SpaceID, hint)
	if failure = path.Err(); failure != nil {
		return emptyJSON, failure
	}
	return *path.OK(), nil
}

func main() {}
