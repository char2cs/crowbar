package export

import (
	witguest "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
)

func Bind(
	router guest.Router,
	release handover.Release,
) guest.Router {
	bound := exports{router: router, release: release}
	witguest.Exports.Activate = bound.activate
	witguest.Exports.Deactivate = bound.deactivate
	witguest.Exports.Migrate = bound.migrate
	witguest.Exports.OnEvent = bound.onEvent
	witguest.Exports.Slot = bound.slot
	witguest.Exports.Action = bound.action
	witguest.Exports.McpCall = bound.mcpCall
	witguest.Exports.Serve = bound.serve
	return router
}
