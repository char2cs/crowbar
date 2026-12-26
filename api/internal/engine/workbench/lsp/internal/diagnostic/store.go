package diagnostic

import (
	"sync"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type Store struct {
	mu       sync.Mutex
	snapshot map[string][]domlsp.Diagnostic
	callback func(domlsp.DiagnosticsEvent)
}

func New() *Store {
	return &Store{snapshot: make(map[string][]domlsp.Diagnostic)}
}

func (d *Store) OnDiagnostics(
	fn func(domlsp.DiagnosticsEvent),
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.callback = fn
}

func (d *Store) Record(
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

func (d *Store) Evict(
	cwd string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.snapshot, cwd)
}

func (d *Store) DiagnosticsSnapshot(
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
