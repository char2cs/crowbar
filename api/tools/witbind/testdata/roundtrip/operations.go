//go:build roundtrip

package roundtrip

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type Operations struct {
	v        *Verifier
	mu       sync.Mutex
	started  int
	drops    int
	finished []bindings.OperationsOutcome
}

func (o *Operations) Drops() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.drops
}

func (o *Operations) Finished() []bindings.OperationsOutcome {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]bindings.OperationsOutcome(nil), o.finished...)
}

func (o *Operations) Start(
	_ context.Context,
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	bindings.Result[bindings.OperationsOperation, bindings.Error],
	error,
) {
	o.mu.Lock()
	o.started++
	id := fmt.Sprintf("op-%d", o.started)
	o.mu.Unlock()
	got := []any{kind, label, folder, thread}
	return reply[bindings.OperationsOperation](o.v, "operations.start", got, []any{"kind", "label", ptr("fk"), (*string)(nil)}, &operation{owner: o, id: id})
}
