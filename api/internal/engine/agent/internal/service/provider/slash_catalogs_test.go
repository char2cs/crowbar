package provider_test

import (
	"context"
	"errors"
	"testing"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type threadWithFolder struct{}

func (threadWithFolder) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	if id != "t1" {
		return record.Record{}, errors.New("no such thread")
	}
	return record.Record{ID: id, ProviderID: claudeID, Cwd: "/no/such/folder"}, nil
}

type missingFolderProber struct{}

func (missingFolderProber) Probe(
	context.Context,
	*descriptor.Descriptor,
	modelspawn.ProbeOptions,
) (
	slash.Catalog,
	error,
) {
	return slash.Catalog{}, discovery.ErrProbeCommandUnavailable
}

func (missingFolderProber) Declared(
	_ *descriptor.Descriptor,
	cwd string,
) slash.Catalog {
	return slash.Catalog{Completeness: "declared", Warnings: []string{cwd}}
}

type refusingDescriptor struct {
	supplier.Descriptors
}

func (refusingDescriptor) Get(
	context.Context,
	string,
) (
	*descriptor.Descriptor,
	error,
) {
	return nil, errors.New("no such provider")
}

func TestProvidersPlaceSlashCatalog_AnswersForAFolderWithoutAThread(t *testing.T) {
	known := provider.New(provider.Deps{Descriptors: anyDescriptor{}, Slash: missingFolderProber{}})
	unknown := provider.New(provider.Deps{Descriptors: refusingDescriptor{}, Slash: missingFolderProber{}})

	catalog, err := known.PlaceSlashCatalog(t.Context(), claudeID, "/repo")

	require.NoError(t, err)
	assert.Equal(t, []string{"/repo"}, catalog.Warnings)
	_, err = unknown.PlaceSlashCatalog(t.Context(), "nope", "/repo")
	assert.Error(t, err)
}

type anyDescriptor struct {
	supplier.Descriptors
}

func (anyDescriptor) Get(
	context.Context,
	string,
) (
	*descriptor.Descriptor,
	error,
) {
	return &descriptor.Descriptor{}, nil
}

func TestProvidersSlashCatalog_RefusesWhenItCannotProbe(t *testing.T) {
	catalogs := provider.New(provider.Deps{Records: threadWithFolder{}, Descriptors: anyDescriptor{}, Slash: missingFolderProber{}})
	tests := []struct {
		name     string
		threadID string
	}{
		{"a thread whose folder is missing", "t1"},
		{"an unknown thread", "nope"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := catalogs.SlashCatalog(t.Context(), tc.threadID)

			require.Error(t, err)
			assert.NotErrorIs(t, err, provider.ErrSlashSuperseded)
		})
	}
}

func liveContext(
	t *testing.T,
) context.Context {
	t.Helper()
	return t.Context()
}

func cancelledContext(
	t *testing.T,
) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func TestSlashError_MapsEachProbeFailureToItsProblem(t *testing.T) {
	tests := []struct {
		name string
		ctx  func(*testing.T) context.Context
		err  error
		want error
	}{
		{"an unsupported provider", liveContext, discovery.ErrCatalogUnsupported, provider.ErrSlashUnsupported},
		{"a timeout", liveContext, discovery.ErrProbeTimeout, provider.ErrSlashTimeout},
		{"a missing command", liveContext, discovery.ErrProbeCommandUnavailable, provider.ErrSlashUnavailable},
		{"too much output", liveContext, discovery.ErrProbeOutputLimit, provider.ErrSlashOutputLimit},
		{"a failing command", liveContext, spawn.ErrCommandFailed, provider.ErrSlashCommandFailed},
		{"malformed output", liveContext, discovery.ErrCatalogMalformedOutput, provider.ErrSlashMalformed},
		{"a newer request cancelling this one", liveContext, context.Canceled, provider.ErrSlashSuperseded},
		{"the caller giving up", cancelledContext, context.Canceled, context.Canceled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.ErrorIs(t, provider.SlashError(tc.ctx(t), tc.err), tc.want)
		})
	}
	assert.NotErrorIs(t, provider.SlashError(t.Context(), errors.New("boom")), provider.ErrSlashTimeout)
}
