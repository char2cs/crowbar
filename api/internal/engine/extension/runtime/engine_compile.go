package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
)

const (
	cacheFailure = "runtime: compile cache: %w"
	storeFailure = "runtime: store compiled module: %w"
)

func (runtime *Engine) Compile(
	ctx context.Context,
	wasm []byte,
) (
	module loader.Module,
	err error,
) {
	digest := sha256.Sum256(wasm)
	key := hex.EncodeToString(digest[:])
	code, hit, err := runtime.cache.Get(key, runtime.config.Version)
	if err != nil {
		return nil, fmt.Errorf(cacheFailure, err)
	}
	if hit {
		return runtime.compiler.Compile(ctx, code)
	}
	module, err = runtime.compiler.Compile(ctx, wasm)
	if err != nil {
		return nil, err
	}
	if err = runtime.cache.Put(key, runtime.config.Version, wasm); err != nil {
		return nil, fmt.Errorf(storeFailure, errors.Join(err, module.Close(ctx)))
	}
	return module, nil
}

func (runtime *Engine) CacheEntries() (
	count int,
	err error,
) {
	return runtime.cache.Entries()
}
