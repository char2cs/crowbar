package event

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func (e Spec) HasChannelBlocks() bool {
	return e.API != nil || e.Hooks != nil
}

func (e Spec) BlockFor(channel wire.Channel) *wire.ChannelBlock {
	if channel == wire.ChannelAPI {
		return e.API
	}
	if channel == wire.ChannelHooks {
		return e.Hooks
	}
	return nil
}

func (e Spec) WireEventFor(channel wire.Channel) (
	wire.Ref,
	string,
) {
	if block := e.BlockFor(channel); block != nil {
		return block.WireEvent()
	}
	if e.HasChannelBlocks() {
		return nil, ""
	}
	return e.WireEvent()
}

func (e Spec) WhenFor(channel wire.Channel) wire.WhenMap {
	if block := e.BlockFor(channel); block != nil {
		return block.When
	}
	if e.HasChannelBlocks() {
		return nil
	}
	return e.When
}

func (e Spec) AnyWireEvent() (
	wire.Ref,
	string,
) {
	if wired, direction := e.WireEvent(); !wired.Empty() {
		return wired, direction
	}
	if wired, direction := e.WireEventFor(wire.ChannelAPI); !wired.Empty() {
		return wired, direction
	}
	return e.WireEventFor(wire.ChannelHooks)
}

func (e Spec) AcceptsAnswer() bool {
	if _, direction := e.AnyWireEvent(); direction != wire.DirectionAsk {
		return false
	}
	if e.Answerable != nil && !*e.Answerable {
		return false
	}
	return len(e.Reply) > 0
}

func (e Spec) LeavesRunningOn(channel wire.Channel) []string {
	block := e.BlockFor(channel)
	if block == nil {
		return nil
	}
	return block.LeavesRunning
}
