package internal

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/metadata"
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
	in.wasm, err = runtime.New(ctx, runtime.Config{
		CacheDir:       filepath.Join(e.home.Root(), wasmCacheDir),
		Version:        metadata.GetVersion(),
		MemoryBudget:   runtime.GlobalMemoryBudget,
		InstanceMemory: runtime.DefaultInstanceMemory,
		Limits:         runtime.Limits{CPU: exportCPUBudget, Wall: exportWallBudget},
		Clock:          e.clock,
		Log:            io.Discard,
	})
	if err != nil {
		return layers{}, nil, fmt.Errorf("runtime: %w", err)
	}
	wasm := in.wasm
	return in, wasm.Close, nil
}
