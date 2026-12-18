package pool_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

var (
	_              pool.Opener = (*pool.RuntimeOpener)(nil)
	errInstantiate             = errors.New("instantiate failed")
)

type fakeRuntime struct {
	instance guest.Instance
	err      error
	imports  wit.Imports
}

func (f *fakeRuntime) Compile(
	context.Context,
	[]byte,
) (
	loader.Module,
	error,
) {
	return nil, nil
}

func (f *fakeRuntime) Instantiate(
	_ context.Context,
	_ loader.Module,
	imports wit.Imports,
) (
	guest.Instance,
	error,
) {
	f.imports = imports
	return f.instance, f.err
}

type runtimeInstance struct{ instantInstance }

func TestRuntimeOpenerOpen(t *testing.T) {
	tests := []struct {
		name     string
		instance guest.Instance
		err      error
	}{
		{name: "instantiates the module with its imports", instance: runtimeInstance{}},
		{name: "instantiate failure is returned", err: errInstantiate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := &fakeRuntime{instance: tt.instance, err: tt.err}
			imports := wit.Imports{}
			opener := pool.NewRuntimeOpener(engine, nil, imports)

			instance, err := opener.Open(context.Background())

			require.ErrorIs(t, err, tt.err)
			require.Equal(t, imports, engine.imports)
			require.Equal(t, tt.err == nil, instance != nil)
		})
	}
}
