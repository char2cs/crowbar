//go:build roundtrip

package work

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rtoperations "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/operations"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type Operations struct {
	v        *verify.Verifier
	mu       sync.Mutex
	started  int
	drops    int
	finished []rtoperations.Outcome
}

func NewOperations(v *verify.Verifier) *Operations {
	return &Operations{v: v}
}

func (o *Operations) Drops() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.drops
}

func (o *Operations) Finished() []rtoperations.Outcome {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]rtoperations.Outcome(nil), o.finished...)
}

func (o *Operations) Start(
	_ context.Context,
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	rtabi.Result[rtoperations.Operation, rttypes.Error],
	error,
) {
	o.mu.Lock()
	o.started++
	id := fmt.Sprintf("op-%d", o.started)
	o.mu.Unlock()
	got := []any{kind, label, folder, thread}
	return verify.Reply[rtoperations.Operation](o.v, "operations.start", got, []any{"kind", "label", verify.Ptr("fk"), (*string)(nil)}, &operation{owner: o, id: id})
}
