package manifest

import (
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const (
	bytesPerMiB       = 1 << 20
	exportActivate    = "activate"
	exportDeactivate  = "deactivate"
	exportOnEvent     = "on-event"
	exportSlot        = "slot"
	exportAction      = "action"
	exportMCPCall     = "mcp-call"
	exportServe       = "serve"
	reasonMemoryRange = "must be at most %d MiB"
	reasonCPURange    = "must be between 1 and %d milliseconds"
)

func validateLimits(parsed Manifest) error {
	memory := parsed.Limits.MemoryMiB
	maxMemory := ceiling.MaxInstanceMemory / bytesPerMiB
	if memory < 0 || memory > maxMemory {
		return rejectf(member(keyLimits, "memory-mib"), reasonMemoryRange, maxMemory)
	}
	for _, name := range slices.Sorted(maps.Keys(parsed.Limits.CPUMs)) {
		if err := validateCPULimit(name, parsed.Limits.CPUMs[name]); err != nil {
			return err
		}
	}
	return nil
}

func validateCPULimit(
	export string,
	milliseconds int,
) error {
	key := member(member(keyLimits, "cpu-ms"), export)
	err := requireOneOf(key, export, exportActivate, exportDeactivate, exportOnEvent, exportSlot, exportAction, exportMCPCall, exportServe)
	if err != nil {
		return err
	}
	maxMilliseconds := int(ceiling.MaxCPUPerExport.Milliseconds())
	if milliseconds < 1 || milliseconds > maxMilliseconds {
		return rejectf(key, reasonCPURange, maxMilliseconds)
	}
	return nil
}
