package spec

func (e EventSpec) HasChannelBlocks() bool {
	return e.API != nil || e.Hooks != nil
}

func (e EventSpec) blockFor(channel Channel) *ChannelBlock {
	if channel == ChannelAPI {
		return e.API
	}
	if channel == ChannelHooks {
		return e.Hooks
	}
	return nil
}

func (e EventSpec) WireEventFor(channel Channel) (
	WireRef,
	string,
) {
	if block := e.blockFor(channel); block != nil {
		return block.wireEvent()
	}
	if e.HasChannelBlocks() {
		return nil, ""
	}
	return e.WireEvent()
}

func (e EventSpec) WhenFor(channel Channel) WhenMap {
	if block := e.blockFor(channel); block != nil {
		return block.When
	}
	if e.HasChannelBlocks() {
		return nil
	}
	return e.When
}

func (e EventSpec) AnyWireEvent() (
	WireRef,
	string,
) {
	if wire, direction := e.WireEvent(); !wire.Empty() {
		return wire, direction
	}
	if wire, direction := e.WireEventFor(ChannelAPI); !wire.Empty() {
		return wire, direction
	}
	return e.WireEventFor(ChannelHooks)
}
