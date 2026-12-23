package export_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"

	witguest "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/export"
)

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func bound(routes guest.Routes) {
	export.Bind(guest.NewRouter(routes), handover.Free)
}

func TestBindReturnsTheRouterAndWiresEveryExport(t *testing.T) {
	router := guest.NewRouter(guest.Routes{})
	requireEqual(t, export.Bind(router, handover.Free), router)
	wired := map[string]bool{
		"activate":   witguest.Exports.Activate != nil,
		"deactivate": witguest.Exports.Deactivate != nil,
		"migrate":    witguest.Exports.Migrate != nil,
		"on-event":   witguest.Exports.OnEvent != nil,
		"slot":       witguest.Exports.Slot != nil,
		"action":     witguest.Exports.Action != nil,
		"mcp-call":   witguest.Exports.McpCall != nil,
		"serve":      witguest.Exports.Serve != nil,
	}
	for name, ok := range wired {
		t.Run(name, func(t *testing.T) {
			requireEqual(t, ok, true)
		})
	}
}
