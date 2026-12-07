package spec

func (d *Descriptor) EventFields(canonical string) (
	FieldMap,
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
	channel Channel,
) (
	FieldMap,
	bool,
) {
	event, ok := d.Events[canonical]
	if !ok {
		return nil, false
	}
	if !event.HasChannelBlocks() {
		return event.Map, true
	}
	block := event.blockFor(channel)
	if block == nil {
		return nil, false
	}
	return block.Map, true
}

func (d *Descriptor) EventWhenFor(
	canonical string,
	channel Channel,
) WhenMap {
	event, ok := d.Events[canonical]
	if !ok {
		return nil
	}
	return event.WhenFor(channel)
}

func (d *Descriptor) EventFixtures(
	canonical string,
	channel Channel,
) []string {
	event, ok := d.Events[canonical]
	if !ok {
		return nil
	}
	if !event.HasChannelBlocks() {
		return event.Fixtures
	}
	block := event.blockFor(channel)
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

func (d *Descriptor) EventSteps(canonical string) *StepsSpec {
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

func (d *Descriptor) EventLocations(canonical string) *LocationsSpec {
	return d.Events[canonical].Locations
}

func (d *Descriptor) EventDiffFiles(canonical string) *DiffFilesSpec {
	return d.Events[canonical].DiffFiles
}

func (d *Descriptor) EventPatch(canonical string) *PatchSpec {
	return d.Events[canonical].Patch
}

func (d *Descriptor) EventRunningTasks(canonical string) *RunningTasksSpec {
	return d.Events[canonical].RunningTasks
}
