package offer_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/release"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

const (
	demoID    = extension.ID("demo")
	component = "wasm"
	manifest  = `manifest: 1
id: demo
name: Demo
version: %s
author: Tester
description: A demo extension.
world: crowbar:extension/extension@1.1.0
wasm: extension.wasm
files:
  extension.wasm: %x
storage-version: 1
grants:
  - net: [example.org]
`
)

var errBroken = errors.New("broken")

type silent struct{}

func (silent) Emit(
	context.Context,
	any,
	event.Fact,
) error {
	return nil
}

type packaged struct {
	version string
	err     error
}

func (p packaged) Manifest(
	extension.ID,
) (
	[]byte,
	error,
) {
	return fmt.Appendf(nil, manifest, p.version, sha256.Sum256([]byte(component))), p.err
}

func (p packaged) File(
	extension.ID,
	string,
) (
	[]byte,
	error,
) {
	return []byte(component), p.err
}

type catalog struct {
	release.Catalog
	err error
}

func (c catalog) Pinned(
	version string,
) release.Reader {
	return packaged{version: version, err: c.err}
}

type world struct {
	catalog   catalog
	installed registry.Registry
}

func newWorld(
	t *testing.T,
) *world {
	t.Helper()
	records := memory.NewBackend(func(held registry.Record) extension.ID { return held.ID })
	books := memory.NewBackend(func(held registry.Book) extension.ID { return held.Extension })
	return &world{installed: registry.New(records, books, silent{})}
}

func (w *world) build() (
	offer.Reader,
	offer.Reviewer,
) {
	return offer.New(w.catalog, w.installed, slog.New(slog.DiscardHandler))
}

func candidate(
	version string,
) (
	offered registry.Candidate,
) {
	offered.ID = demoID
	offered.Release.Version = typed(offered.Release.Version, version)
	offered.Release.Digest = "digest-" + version
	return offered
}

func typed[T ~string](
	_ T,
	raw string,
) T {
	return T(raw)
}

func (w *world) stageUpdate(
	t *testing.T,
) {
	t.Helper()
	require.NoError(t, w.installed.Installing.Install(t.Context(), candidate("1.0.0")))
	require.NoError(t, w.installed.Approvals.Grants().Register(t.Context(), demoID, registry.Ask{}))
	require.NoError(t, w.installed.Staging.Stage(t.Context(), candidate("1.1.0")))
}

func TestStoredReader(t *testing.T) {
	tests := []struct {
		name  string
		check func(t *testing.T, given *world)
	}{
		{"a staged update is found with its digest", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.stageUpdate(t)
			reader, _ := given.build()

			_, unpacked, err := reader.Staged(t.Context(), demoID)

			require.NoError(t, err)
			assert.Equal(t, unpack.Result{ID: demoID, Version: "1.1.0", Digest: "digest-1.1.0"}, unpacked)
		}},
		{"an installed extension with nothing staged is not found", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			require.NoError(t, given.installed.Installing.Install(t.Context(), candidate("1.0.0")))
			reader, _ := given.build()

			_, _, err := reader.Staged(t.Context(), demoID)

			require.ErrorAs(t, err, new(fault.NotFound))
		}},
		{"the current offer is read at the current version", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.stageUpdate(t)
			reader, _ := given.build()
			held, _, err := reader.Staged(t.Context(), demoID)
			require.NoError(t, err)

			current, err := reader.Current(held)

			require.NoError(t, err)
			assert.Equal(t, "Demo", current.Entry.Name)
		}},
		{"a package that cannot be read is reported", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.catalog.err = fs.ErrPermission
			reader, _ := given.build()

			_, _, _, err := reader.Of(unpack.Result{ID: demoID, Version: "1.0.0"})

			require.ErrorIs(t, err, fs.ErrPermission)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.check(t, newWorld(t))
		})
	}
}
