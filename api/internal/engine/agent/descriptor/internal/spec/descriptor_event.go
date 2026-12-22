package spec

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/task"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func (d *Descriptor) EventFields(canonical string) (
	wire.FieldMap,
	bool,
) {
	event, ok := d.Events[canonical]
	if !ok {
		return nil, false
	}
	return event.Map, true
}

func (d *Descriptor) EventFieldsFor(
	canonical string,
	channel wire.Channel,
) (
	wire.FieldMap,
	bool,
) {
	event, ok := d.Events[canonical]
	if !ok {
		return nil, false
	}
	if !event.HasChannelBlocks() {
		return event.Map, true
	}
	block := event.BlockFor(channel)
	if block == nil {
		return nil, false
	}
	return block.Map, true
}

func (d *Descriptor) EventWhenFor(
	canonical string,
	channel wire.Channel,
) wire.WhenMap {
	event, ok := d.Events[canonical]
	if !ok {
		return nil
	}
	return event.WhenFor(channel)
}

func (d *Descriptor) EventFixtures(
	canonical string,
	channel wire.Channel,
) []string {
	event, ok := d.Events[canonical]
	if !ok {
		return nil
	}
	if !event.HasChannelBlocks() {
		return event.Fixtures
	}
	block := event.BlockFor(channel)
	if block == nil {
		return nil
	}
	return block.Fixtures
}

func (d *Descriptor) EventRequired(canonical string) []string {
	return d.Events[canonical].Required
}

func (d *Descriptor) EventSurfaces(canonical string) []string {
	return d.Events[canonical].Surfaces
}

func (d *Descriptor) EventSteps(canonical string) *payload.StepsSpec {
	return d.Events[canonical].Steps
}

func (d *Descriptor) EventStatusMap(canonical string) map[string]string {
	return d.Events[canonical].StatusMap
}

func (d *Descriptor) EventKindMap(canonical string) map[string]string {
	return d.Events[canonical].KindMap
}

func (d *Descriptor) EventShellKindMap(canonical string) map[string]string {
	return d.Events[canonical].ShellKindMap
}

func (d *Descriptor) EventLocations(canonical string) *payload.LocationsSpec {
	return d.Events[canonical].Locations
}

func (d *Descriptor) EventDiffFiles(canonical string) *payload.DiffFilesSpec {
	return d.Events[canonical].DiffFiles
}

func (d *Descriptor) EventPatch(canonical string) *payload.PatchSpec {
	return d.Events[canonical].Patch
}

func (d *Descriptor) EventRunningTasks(canonical string) *task.RunningTasksSpec {
	return d.Events[canonical].RunningTasks
}
