package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"

	partite "github.com/partite-ai/wacogo"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/experimental"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/compilecache"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
)

const (
	loaderFailure = "runtime: new loader: %w"
	cacheFailure  = "runtime: compile cache: %w"
	admitFailure  = "runtime: admit instance: %w"
	storeFailure  = "runtime: store compiled module: %w"
	nativeFailure = "runtime: native code cache: %w"
	nativeDir     = "native"
)

type Wacogo struct {
	config Config
	engine *partite.Engine
	loader *wacogo.Loader
	cache  *compilecache.Cache
	memory *wacogo.MemoryBudget
	native wazero.CompilationCache
}

func New(
	ctx context.Context,
	config Config,
) (
	runtime *Wacogo,
	err error,
) {
	native, err := wazero.NewCompilationCacheWithDir(filepath.Join(config.CacheDir, nativeDir))
	if err != nil {
		return nil, fmt.Errorf(nativeFailure, err)
	}
	runtimeConfig := wazero.NewRuntimeConfig().WithCompilationCache(native).WithCloseOnContextDone(true)
	engine := partite.NewEngine(ctx, partite.WithRuntimeConfig(runtimeConfig))
	loader, err := wacogo.NewLoader(ctx, engine, config.Log)
	if err != nil {
		err = errors.Join(err, engine.Close(ctx), native.Close(ctx))
		return nil, fmt.Errorf(loaderFailure, err)
	}
	return &Wacogo{
		config: config,
		engine: engine,
		loader: loader,
		cache:  compilecache.New(config.CacheDir),
		memory: wacogo.NewMemoryBudget(config.MemoryBudget),
		native: native,
	}, nil
}

func (runtime *Wacogo) Close(ctx context.Context) (err error) {
	return errors.Join(runtime.loader.Close(ctx), runtime.engine.Close(ctx), runtime.native.Close(ctx))
}

func (runtime *Wacogo) CacheEntries() (
	count int,
	err error,
) {
	return runtime.cache.Entries()
}

func (runtime *Wacogo) Compile(
	ctx context.Context,
	wasm []byte,
) (
	module Module,
	err error,
) {
	digest := sha256.Sum256(wasm)
	key := hex.EncodeToString(digest[:])
	code, hit, err := runtime.cache.Get(key, runtime.config.Version)
	if err != nil {
		return nil, fmt.Errorf(cacheFailure, err)
	}
	if hit {
		return runtime.loader.Compile(ctx, code)
	}
	module, err = runtime.loader.Compile(ctx, wasm)
	if err != nil {
		return nil, err
	}
	if err = runtime.cache.Put(key, runtime.config.Version, wasm); err != nil {
		return nil, fmt.Errorf(storeFailure, errors.Join(err, module.Close(ctx)))
	}
	return module, nil
}

func (runtime *Wacogo) Instantiate(
	ctx context.Context,
	module Module,
	imports Host,
) (
	instance Instance,
	err error,
) {
	account, err := runtime.memory.Admit(runtime.config.InstanceMemory)
	if err != nil {
		return nil, fmt.Errorf(admitFailure, err)
	}
	budget := wacogo.NewBudget(runtime.config.Clock)
	memoryCtx := experimental.WithMemoryAllocator(ctx, account)
	inner, err := runtime.loader.Instantiate(memoryCtx, module, budget.Wrap(imports))
	if err != nil {
		account.Close()
		return nil, err
	}
	return &guest{inner: inner, budget: budget, limits: runtime.config.Limits, account: account}, nil
}
