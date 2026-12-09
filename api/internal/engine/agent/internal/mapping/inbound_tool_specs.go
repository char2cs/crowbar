package mapping

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type inboundToolSpecs struct {
	status     map[string]string
	kinds      map[string]string
	shellKinds map[string]string
	locations  *descriptor.LocationsSpec
	diffFiles  *descriptor.DiffFilesSpec
	patch      *descriptor.PatchSpec
}
