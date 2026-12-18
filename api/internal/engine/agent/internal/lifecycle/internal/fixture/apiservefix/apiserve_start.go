package apiservefix

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type FakeOrigins struct{}

func (FakeOrigins) Origin(
	_ string,
	_ string,
	_ string,
) protocol.ApidriverOrigin {
	return nil
}

type FakePlan struct{}

func (FakePlan) Steps(
	_ *spawn.AliasDescriptor,
	_ model.Selection,
) []spawn.Step {
	return nil
}

func (FakePlan) APISteps(
	_ *spawn.AliasDescriptor,
	_ model.Selection,
) []spawn.Step {
	return nil
}

func (FakePlan) Resolve(
	_ *spawn.AliasDescriptor,
	selection model.Selection,
) model.Selection {
	return selection
}
