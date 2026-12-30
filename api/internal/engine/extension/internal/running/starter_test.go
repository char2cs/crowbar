package running_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	state "github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/report"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/running"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type extensionID = extension.ID

const (
	demoID    = extension.ID("demo")
	component = "\x00asm\x0d\x00\x01\x00"
	manifest  = `manifest: 1
id: demo
name: Demo
version: 1.0.0
author: Tester
description: A demo extension.
world: crowbar:extension/extension@1.0.0
wasm: extension.wasm
files:
  extension.wasm: %x
storage-version: 1
`
)

type stored struct {
	manifestErr error
	fileErr     error
}

func (s stored) Manifest(
	extension.ID,
) (
	[]byte,
	error,
) {
	return fmt.Appendf(nil, manifest, sha256.Sum256([]byte(component))), s.manifestErr
}

func (s stored) File(
	extension.ID,
	string,
) (
	[]byte,
	error,
) {
	return []byte(component), s.fileErr
}

type module struct {
	loader.Module
}

func (module) Close(
	context.Context,
) error {
	return nil
}

type instanceOf struct {
	guest.Instance
}

func (instanceOf) Call(
	context.Context,
	string,
	...any,
) (
	[]any,
	error,
) {
	return []any{"served"}, nil
}

func (instanceOf) Usage() guest.Usage {
	return guest.Usage{}
}

func (instanceOf) Close(
	context.Context,
) error {
	return nil
}

type runtime struct {
	compiled   int
	compileErr error
}

func (r *runtime) Compile(
	context.Context,
	[]byte,
) (
	loader.Module,
	error,
) {
	r.compiled++
	return module{}, r.compileErr
}

func (r *runtime) Instantiate(
	context.Context,
	loader.Module,
	wit.Imports,
	guest.Limits,
) (
	guest.Instance,
	error,
) {
	return instanceOf{}, nil
}

type served struct {
	contract.Contract
}

func (served) Imports(
	extension.ID,
	contract.ImportPorts,
) wit.Imports {
	return wit.Imports{}
}

func (served) Exports(
	instance guest.Instance,
	_ extension.ID,
	_ string,
) exporter.Exports {
	return serving{instance: instance}
}

type serving struct {
	exporter.Exports
	instance guest.Instance
}

func (s serving) Serve(
	ctx context.Context,
	_ string,
	_ string,
	_ string,
	_ model.Context,
) (
	string,
	error,
) {
	results, err := s.instance.Call(ctx, "serve")
	if err != nil {
		return "", err
	}
	return fmt.Sprint(results[0]), nil
}

type idle struct{}

func (idle) Now() time.Time {
	return time.Unix(0, 0)
}

func (idle) After(
	time.Duration,
) <-chan time.Time {
	return nil
}

func refused(
	extension.ID,
) error {
	return errBroken
}

func ignoreTrap(
	context.Context,
	extension.ID,
) {
}

func ignoreState(
	extension.ID,
	state.State,
) {
}

func admitted(
	extension.ID,
) error {
	return nil
}

type world struct {
	inflight *marks
	wasm     *runtime
	ports    running.Ports
}

func newWorld(
	t *testing.T,
) *world {
	t.Helper()
	inflight, wasm, hosts := &marks{}, &runtime{}, host.NewTable()
	t.Cleanup(func() {
		for _, started := range hosts.TakeAll() {
			assert.NoError(t, started.Pool.Lifecycle.Close(context.Background()))
		}
	})
	return &world{inflight: inflight, wasm: wasm, ports: running.Ports{
		Admit:       admitted,
		Name:        extension.ID.String,
		Hosts:       hosts,
		Reader:      stored{},
		Wasm:        wasm,
		Contract:    served{},
		Imports:     &contract.ImportPorts{},
		Clock:       idle{},
		Reporter:    report.NewSlog(slog.New(slog.DiscardHandler)),
		Inflight:    inflight,
		Containment: containment.New(time.Now, ignoreState, ignoreTrap),
	}}
}

func (w *world) build() (
	running.Instances,
	running.Guard,
) {
	return running.New(w.ports)
}

func serve(
	t *testing.T,
	instances running.Instances,
) (
	string,
	error,
) {
	t.Helper()
	return instances.Serve(t.Context(), demoID, interopport.InteropBackgroundLane, "demo:iface", "run", "{}", model.Context{}, bound.ContextChain{})
}

func TestStarter(t *testing.T) {
	tests := []struct {
		name  string
		check func(t *testing.T, given *world)
	}{
		{"an extension that may not start is refused", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.ports.Admit = refused
			instances, _ := given.build()

			_, err := serve(t, instances)

			require.ErrorIs(t, err, errBroken)
			assert.Zero(t, given.wasm.compiled)
		}},
		{"one running copy answers every call", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			instances, _ := given.build()

			for range 2 {
				got, err := serve(t, instances)
				require.NoError(t, err)
				assert.Equal(t, "served", got)
			}
			assert.Equal(t, 1, given.wasm.compiled)
		}},
		{"a package that cannot be read names the extension", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.ports.Reader = stored{fileErr: errBroken}
			instances, _ := given.build()

			_, err := instances.Opener(t.Context(), demoID)

			require.ErrorIs(t, err, errBroken)
			require.ErrorContains(t, err, "start demo")
		}},
		{"a component that does not compile is refused", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.wasm.compileErr = errBroken
			instances, _ := given.build()

			_, err := instances.Opener(t.Context(), demoID)

			require.ErrorIs(t, err, errBroken)
		}},
		{"a manifest that cannot be read is refused", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.ports.Reader = stored{manifestErr: errBroken}
			instances, _ := given.build()

			_, err := instances.Opener(t.Context(), demoID)

			require.ErrorIs(t, err, errBroken)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.check(t, newWorld(t))
		})
	}
}
