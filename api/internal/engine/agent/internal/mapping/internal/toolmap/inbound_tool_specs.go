package toolmap

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type InboundToolSpecs struct {
	Status     map[string]string
	Kinds      map[string]string
	ShellKinds map[string]string
	Locations  *descriptor.LocationsSpec
	DiffFiles  *descriptor.DiffFilesSpec
	Patch      *descriptor.PatchSpec
}
