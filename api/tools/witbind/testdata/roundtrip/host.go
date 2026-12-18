//go:build roundtrip

package roundtrip

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/partite-ai/wacogo"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
	rtguest "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/guest"
)

type Host struct {
	Guest      rtguest.Exports
	Verifier   *Verifier
	Operations *Operations
	Process    *Process
	Log        *Log
	closers    []func(context.Context) error
}

func (h *Host) Close(ctx context.Context) error {
	var errs []error
	for index := len(h.closers) - 1; index >= 0; index-- {
		errs = append(errs, h.closers[index](ctx))
	}
	return errors.Join(errs...)
}

func (h *Host) imports() bindings.Imports {
	v := h.Verifier
	return bindings.Imports{
		WallClock:   newWallClockFake(),
		Random:      newRandomFake(),
		Calls:       callsFake{v: v},
		Constraints: constraintsFake{v: v},
		Decorations: decorationsFake{v: v},
		Events:      eventsFake{v: v},
		Folders:     foldersFake{v: v},
		Fs:          fsFake{v: v},
		Interop:     interopFake{v: v},
		Log:         h.Log,
		Migration:   migrationFake{v: v},
		Net:         netFake{v: v},
		Operations:  h.Operations,
		Process:     h.Process,
		Secret:      secretFake{v: v},
		Settings:    settingsFake{v: v},
		Spaces:      spacesFake{v: v},
		Storage:     storageFake{v: v},
		Threads:     threadsFake{v: v},
	}
}

func Load(
	ctx context.Context,
	engine *wacogo.Engine,
	wasmPath string,
) (
	host *Host,
	err error,
) {
	wasm, err := os.ReadFile(wasmPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", wasmPath, err)
	}
	host = &Host{Verifier: &Verifier{}, Log: &Log{}}
	host.Operations = &Operations{v: host.Verifier}
	host.Process = &Process{v: host.Verifier}
	if err = host.instantiate(ctx, engine, wasm); err != nil {
		return nil, errors.Join(err, host.Close(ctx))
	}
	return host, nil
}

func (h *Host) instantiate(
	ctx context.Context,
	engine *wacogo.Engine,
	wasm []byte,
) error {
	binds, err := bindings.NewBindings(ctx, engine)
	if err != nil {
		return fmt.Errorf("bindings: %w", err)
	}
	h.closers = append(h.closers, binds.Close)
	linked, err := binds.Link(ctx, h.imports())
	if err != nil {
		return fmt.Errorf("link: %w", err)
	}
	h.closers = append(h.closers, linked.Close)
	component, err := engine.LoadComponent(ctx, bytes.NewReader(wasm))
	if err != nil {
		return fmt.Errorf("load component: %w", err)
	}
	h.closers = append(h.closers, component.Close)
	instance, err := component.Instantiate(ctx, linked.Options()...)
	if err != nil {
		return fmt.Errorf("instantiate: %w", err)
	}
	h.closers = append(h.closers, instance.Close)
	h.Guest, err = rtguest.Bind(linked.Caller(), instance)
	if err != nil {
		return fmt.Errorf("bind guest: %w", err)
	}
	return nil
}
