package parse

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func checkChannelSplit(
	providerID string,
	name string,
	e event.Spec,
) error {
	if !e.HasChannelBlocks() {
		return nil
	}
	if err := checkNoFlatForm(providerID, name, e); err != nil {
		return err
	}
	for _, channel := range []wire.Channel{wire.ChannelAPI, wire.ChannelHooks} {
		if err := checkChannelBlock(providerID, name, channel, blockFor(e, channel)); err != nil {
			return err
		}
	}
	return nil
}

func checkNoFlatForm(
	providerID string,
	name string,
	e event.Spec,
) error {
	if declaresFlatWire(e) {
		return fmt.Errorf(
			"descriptor: %s: event %q declares both a flat in:/out:/ask: and a "+
				"channel block (api:/hooks:) — pick one form", providerID, name,
		)
	}
	if len(e.When) > 0 || len(e.Map) > 0 {
		return fmt.Errorf(
			"descriptor: %s: event %q declares channel blocks but also a flat "+
				"when:/map: — pick one form", providerID, name,
		)
	}
	return nil
}

func blockFor(
	e event.Spec,
	channel wire.Channel,
) *wire.ChannelBlock {
	if channel == wire.ChannelHooks {
		return e.Hooks
	}
	return e.API
}

func checkChannelBlock(
	providerID string,
	name string,
	channel wire.Channel,
	block *wire.ChannelBlock,
) error {
	if block == nil {
		return nil
	}
	if !block.In.Empty() && !block.Ask.Empty() {
		return fmt.Errorf(
			"descriptor: %s: event %q's %s: block declares both in: and ask: — pick one",
			providerID, name, channel,
		)
	}
	return checkByWire(providerID, name, channel, block)
}

func checkByWire(
	providerID string,
	name string,
	channel wire.Channel,
	block *wire.ChannelBlock,
) error {
	wired := block.Ask
	if wired.Empty() {
		wired = block.In
	}
	for key := range block.ByWire {
		if !wired.Has(key) {
			return fmt.Errorf(
				"descriptor: %s: event %q's %s: block's by_wire: names %q, "+
					"which is not one of its own in:/ask: wire names",
				providerID, name, channel, key,
			)
		}
	}
	return nil
}

func declaresFlatWire(e event.Spec) bool {
	return !e.In.Empty() || !e.Out.Empty() || !e.Ask.Empty()
}
