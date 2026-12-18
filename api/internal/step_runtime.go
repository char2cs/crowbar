package internal

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	wasmCacheDir     = "cache/wasm"
	exportCPUBudget  = 2 * time.Second
	exportWallBudget = 35 * time.Minute
)

func openWasm(
	ctx context.Context,
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	engine, err := runtime.New(ctx, runtime.Config{
		CacheDir:       filepath.Join(e.home.Root(), wasmCacheDir),
		Version:        e.version,
		MemoryBudget:   memory.GlobalLimit,
		InstanceMemory: memory.DefaultInstanceLimit,
		Limits:         budget.Limits{CPU: exportCPUBudget, Wall: exportWallBudget},
		Clock:          e.budget,
		Log:            io.Discard,
	})
	if err != nil {
		return layers{}, nil, fmt.Errorf("runtime: %w", err)
	}
	in.wasm = engine
	return in, engine.Close, nil
}
