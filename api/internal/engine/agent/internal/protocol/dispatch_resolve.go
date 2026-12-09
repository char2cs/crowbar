package protocol

import (
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const dispatchOutbound = "out"

func ResolveDispatch(
	d *descriptor.Descriptor,
	wireMethod string,
	params map[string]any,
) (
	canonical string,
	ok bool,
) {
	primary, _ := dispatchMatches(d, wireMethod, params)
	if len(primary) == 0 {
		return "", false
	}
	return primary[0], true
}

func DispatchRiders(
	d *descriptor.Descriptor,
	wireMethod string,
	params map[string]any,
) []string {
	_, riders := dispatchMatches(d, wireMethod, params)
	return riders
}

func dispatchMatches(
	d *descriptor.Descriptor,
	wireMethod string,
	params map[string]any,
) (
	primary []string,
	riders []string,
) {
	for _, name := range slices.Sorted(maps.Keys(d.Events)) {
		event := d.Events[name]
		if !dispatchAccepts(d, name, wireMethod, params) {
			continue
		}
		if event.Also {
			riders = append(riders, name)
			continue
		}
		primary = append(primary, name)
	}
	return primary, riders
}

func dispatchAccepts(
	d *descriptor.Descriptor,
	name string,
	wireMethod string,
	params map[string]any,
) bool {
	event := d.Events[name]
	hooksOnly := !event.HasChannelBlocks() && d.TransportFor(name) == string(descriptor.ChannelHooks)
	if hooksOnly {
		return false
	}
	wire, direction := event.WireEventFor(descriptor.ChannelAPI)
	if direction == dispatchOutbound || !wire.Has(wireMethod) {
		return false
	}
	return mapping.Match(params, event.WhenFor(descriptor.ChannelAPI))
}
