package contribution

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const bytesPerMiB = 1 << 20

func Decode(
	data []byte,
) (
	unpack.Spec,
	error,
) {
	parsed, err := manifest.Parse(data)
	if err != nil {
		return unpack.Spec{}, err
	}
	return unpack.Spec{
		ID:      parsed.ID,
		Version: parsed.Version,
		Wasm:    parsed.Wasm,
		Files:   parsed.Files,
		Memory:  uint64(max(parsed.Limits.MemoryMiB, 0)) * bytesPerMiB,
		CPU:     cpuBudgets(parsed.Limits.CPUMs),
	}, nil
}

func cpuBudgets(
	milliseconds map[string]int,
) (
	budgets map[string]time.Duration,
) {
	if len(milliseconds) == 0 {
		return nil
	}
	budgets = make(map[string]time.Duration, len(milliseconds))
	for export, declared := range milliseconds {
		budgets[export] = time.Duration(declared) * time.Millisecond
	}
	return budgets
}
