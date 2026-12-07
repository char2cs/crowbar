package lsp

import (
	"sync"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type diagnostics struct {
	mu       sync.Mutex
	snapshot map[string][]domlsp.Diagnostic
	callback func(domlsp.DiagnosticsEvent)
}

func newDiagnostics() *diagnostics {
	return &diagnostics{snapshot: make(map[string][]domlsp.Diagnostic)}
}

func (d *diagnostics) OnDiagnostics(
	fn func(domlsp.DiagnosticsEvent),
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.callback = fn
}

func (d *diagnostics) record(
	event domlsp.DiagnosticsEvent,
) {
	d.mu.Lock()
	d.snapshot[event.WsID] = event.Diagnostics
	callback := d.callback
	d.mu.Unlock()
	if callback != nil {
		callback(event)
	}
}

func (d *diagnostics) evict(
	cwd string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.snapshot, cwd)
}

func (d *diagnostics) DiagnosticsSnapshot(
	cwd string,
) []domlsp.Diagnostic {
	d.mu.Lock()
	defer d.mu.Unlock()
	diags, ok := d.snapshot[cwd]
	if !ok {
		return []domlsp.Diagnostic{}
	}
	return diags
}
