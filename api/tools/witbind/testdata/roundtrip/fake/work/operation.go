//go:build roundtrip

package work

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rtoperations "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/operations"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type operation struct {
	owner *Operations
	id    string
}

func (p *operation) Id(
	_ context.Context,
) (
	string,
	error,
) {
	return p.id, nil
}

func (p *operation) SaveState(
	_ context.Context,
	state string,
) error {
	p.owner.v.Matches("operations.save-state", state, `{"s":1}`)
	return nil
}

func (p *operation) Progress(
	_ context.Context,
	percent *uint8,
	text string,
) error {
	if percent == nil {
		p.owner.v.Matches("operations.progress-unknown", text, "unknown")
		return nil
	}
	p.owner.v.Matches("operations.progress", []any{*percent, text}, []any{uint8(50), "half"})
	return nil
}

func (p *operation) Cancelled(
	_ context.Context,
) (
	bool,
	error,
) {
	return true, nil
}

func (p *operation) Finish(
	_ context.Context,
	outcome rtoperations.Outcome,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	p.owner.mu.Lock()
	p.owner.finished = append(p.owner.finished, outcome)
	p.owner.mu.Unlock()
	return verify.Unit()
}

func (p *operation) Drop(_ context.Context) error {
	p.owner.mu.Lock()
	p.owner.drops++
	p.owner.mu.Unlock()
	return nil
}
