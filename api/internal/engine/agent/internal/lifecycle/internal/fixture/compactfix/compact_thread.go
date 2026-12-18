package compactfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type FakeCalls struct {
	Wire    string
	Payload map[string]string
	Ok      bool
	Kinds   []string
	Values  []map[string]string
}

func (c *FakeCalls) OutboundCall(
	_ *spawn.AliasDescriptor,
	kind string,
	values map[string]string,
) (
	string,
	map[string]string,
	bool,
) {
	c.Kinds = append(c.Kinds, kind)
	c.Values = append(c.Values, values)
	return c.Wire, c.Payload, c.Ok
}

type FakePrompts struct {
	Err       error
	Texts     []string
	RequestID []string
}

func (p *FakePrompts) Submit(
	_ context.Context,
	_ string,
	text string,
	requestID string,
) error {
	p.Texts = append(p.Texts, text)
	p.RequestID = append(p.RequestID, requestID)
	return p.Err
}
