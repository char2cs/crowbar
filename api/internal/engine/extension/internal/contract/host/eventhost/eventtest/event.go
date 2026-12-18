package eventtest

import (
	"context"
	"encoding/json"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
)

type FakeSchemas map[string]string

func (f FakeSchemas) Schema(
	_ domain.ExtensionID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	raw, declared := f[name]
	return json.RawMessage(raw), declared
}

func NewHostAtomic() hostAtomic {
	return hostAtomic{}
}

type hostAtomic struct{}

func (hostAtomic) Atomically(
	_ context.Context,
	fn func(native any) error,
) error {
	return fn("host-tx")
}

func NewEvents(
	emitted *RecordedFacts,
	clock scope.Clock,
) eventhost.Events {
	return eventhost.New(storagetest.Owner, FakeSchemas{"git.review-changed": ReviewSchema}, emitted, NewHostAtomic(), clock)
}

type RecordedFacts struct {
	Facts   []event.Fact
	Txs     []any
	Failure error
}

func (r *RecordedFacts) Emit(
	_ context.Context,
	tx any,
	fact event.Fact,
) error {
	r.Facts = append(r.Facts, fact)
	r.Txs = append(r.Txs, tx)
	return r.Failure
}

const ReviewSchema = `{"type":"object","required":["thread"],"properties":{"thread":{"type":"string"}},"additionalProperties":false}`

type SteppingClock struct{ Current time.Time }

func (c *SteppingClock) Now() time.Time { return c.Current }
