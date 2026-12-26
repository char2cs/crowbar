package instance

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"

	"github.com/stretchr/testify/require"
)

func TestInstanceChildResourceIsReadAndDropped(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	const chunks = 5
	child := &childFake{chunks: chunks}
	instance := instantiateFixture(ctx, t, linker, module, wit.Imports{Process: processFake{child: child}})
	results, err := instance.Call(ctx, "action", "block-read", testContext(), "")
	require.NoError(t, err)
	require.False(t, actionOutcome(t, results).Failed)
	require.Equal(t, chunks, child.reads)
	require.Equal(t, 1, child.drops)
	require.False(t, instance.Held())
}

func TestInstanceCloseReleasesOnlyItsOwnHandles(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	closing, surviving := &childFake{}, &childFake{}
	operation := &operationFake{}
	first := instantiateFixture(ctx, t, linker, module, wit.Imports{
		Process:    processFake{child: closing},
		Operations: operationsFake{operation: operation},
	})
	second := instantiateFixture(ctx, t, linker, module, wit.Imports{Process: processFake{child: surviving}})
	_, err := first.imports.Process.Run(ctx, witprocess.Command{})
	require.NoError(t, err)
	_, err = first.imports.Operations.Start(ctx, "kind", "label", nil, nil)
	require.NoError(t, err)
	_, err = second.imports.Process.Run(ctx, witprocess.Command{})
	require.NoError(t, err)
	require.NoError(t, first.Close(ctx))
	require.False(t, first.Held())
	require.Equal(t, 1, closing.kills)
	require.Equal(t, 1, closing.drops)
	require.Equal(t, 1, operation.drops)
	require.True(t, second.Held())
	require.Zero(t, surviving.kills)
	require.Zero(t, surviving.drops)
}

func TestInstanceCrashReleasesItsHandles(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	child := &childFake{}
	crashing := instantiateFixture(ctx, t, linker, module, wit.Imports{
		Process: processFake{child: child},
		Storage: storageFake{},
	})
	_, err := crashing.imports.Process.Run(ctx, witprocess.Command{})
	require.NoError(t, err)
	_, err = crashing.Call(ctx, "action", "panic-import", testContext(), "")
	var crashed *crash.Error
	require.ErrorAs(t, err, &crashed)
	require.False(t, crashing.Held())
	require.Equal(t, 1, child.kills)
	require.Equal(t, 1, child.drops)
}

func TestInstanceBlockedImportDoesNotHoldOtherInstances(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	rust := compileFixture(ctx, t, linker, rustFixture)
	tinygo := compileFixture(ctx, t, linker, tinygoFixture)
	blocking := &childFake{entered: make(chan struct{}), release: make(chan struct{})}
	blocked := instantiateFixture(ctx, t, linker, rust, wit.Imports{Process: processFake{child: blocking}})
	sibling := instantiateFixture(ctx, t, linker, rust, wit.Imports{})
	other := instantiateFixture(ctx, t, linker, tinygo, wit.Imports{})
	finished := make(chan error, 1)
	go func() {
		_, err := blocked.Call(ctx, "action", "block-read", testContext(), "")
		finished <- err
	}()
	<-blocking.entered
	for _, instance := range []*running{sibling, other} {
		results, err := instance.Call(ctx, "action", "plain", testContext(), "")
		require.NoError(t, err)
		require.Equal(t, "plain", actionOutcome(t, results).Ok.Value)
	}
	close(blocking.release)
	require.NoError(t, <-finished)
}

func TestInstanceHostImportPanicIsAClassifiedCrash(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	crashing := instantiateFixture(ctx, t, linker, module, wit.Imports{Storage: storageFake{}})
	healthy := instantiateFixture(ctx, t, linker, module, wit.Imports{})
	_, err := crashing.Call(ctx, "action", "panic-import", testContext(), "")
	var crashed *crash.Error
	require.ErrorAs(t, err, &crashed)
	require.Equal(t, "action", crashed.Action)
	results, err := healthy.Call(ctx, "action", "plain", testContext(), "")
	require.NoError(t, err)
	require.Equal(t, "plain", actionOutcome(t, results).Ok.Value)
}

func TestInstanceRoutesHostCallsToItsOwnImports(t *testing.T) {
	ctx := context.Background()
	linker := newTestLoader(ctx, t)
	module := compileFixture(ctx, t, linker, rustFixture)
	firstFolders, secondFolders := &foldersFake{}, &foldersFake{}
	first := instantiateFixture(ctx, t, linker, module, wit.Imports{Folders: firstFolders})
	second := instantiateFixture(ctx, t, linker, module, wit.Imports{Folders: secondFolders})
	for _, call := range []struct {
		instance *running
		hint     string
	}{{first, "one"}, {second, "two"}, {first, "three"}} {
		_, err := call.instance.Call(ctx, "action", "allocate", testContext(), call.hint)
		require.NoError(t, err)
	}
	require.Equal(t, [][2]string{{testSpaceID, "one"}, {testSpaceID, "three"}}, firstFolders.allocated)
	require.Equal(t, [][2]string{{testSpaceID, "two"}}, secondFolders.allocated)
}
