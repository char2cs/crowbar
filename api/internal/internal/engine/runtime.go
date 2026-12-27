package engine

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

const (
	wasmCacheDir     = "cache/wasm"
	exportCPUBudget  = 150 * time.Second
	exportWallBudget = 35 * time.Minute
	exportMigrate    = "migrate"
)

func OpenWasm(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	in.Wasm, err = runtime.New(ctx, runtime.Config{
		CacheDir:       filepath.Join(e.Home.Root(), wasmCacheDir),
		Version:        e.Version,
		MemoryBudget:   memory.GlobalLimit,
		InstanceMemory: memory.DefaultInstanceLimit,
		Limits: budget.Limits{
			CPU:       exportCPUBudget,
			Wall:      exportWallBudget,
			PerExport: map[string]time.Duration{exportMigrate: 0},
		},
		Clock: e.Budget,
		Log:   io.Discard,
	})
	if err != nil {
		return stack.Layers{}, nil, fmt.Errorf("runtime: %w", err)
	}
	wasm := in.Wasm
	return in, wasm.Close, nil
}
