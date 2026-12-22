package interop_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestInteropAvailable(t *testing.T) {
	tests := []struct {
		name      string
		directory fakeDirectory
		consumer  extension.ID
		iface     string
		want      bool
	}{
		{name: "enabled provider", directory: forgeDirectory(), consumer: "deploy", iface: forge, want: true},
		{name: "provider off", directory: offDirectory(), consumer: "deploy", iface: forge, want: false},
		{name: "interface not in uses", directory: forgeDirectory(), consumer: "stranger", iface: forge, want: false},
		{name: "unknown interface", directory: forgeDirectory(), consumer: "deploy", iface: "crowbar:other/x", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			served := interop.NewServed(tt.directory, approved(), &fakeProviders{})

			require.Equal(t, tt.want, served.Available(tt.consumer, tt.iface))
		})
	}
}

func TestInteropCatalogue(t *testing.T) {
	tests := []struct {
		name      string
		directory fakeDirectory
		available bool
	}{
		{name: "enabled provider is listed available", directory: forgeDirectory(), available: true},
		{name: "disabled provider is listed unavailable", directory: offDirectory()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			served := interop.NewServed(tt.directory, approved(), &fakeProviders{})

			got := served.Catalogue()

			require.Equal(t, []interopport.InteropEntry{{
				Iface:     forge,
				Functions: []string{"pull-request-for"},
				Events:    []string{"forge.pr-changed"},
				Provider:  "git",
				Available: tt.available,
			}}, got)
		})
	}
}

func TestInteropAdmits(t *testing.T) {
	broken := errors.New("store down")
	needs := verdict.Denied{Denial: verdict.RequireApproval("git", "use:" + forge)}
	tests := []struct {
		name       string
		directory  fakeDirectory
		subscriber extension.ID
		event      string
		verdict    error
		want       bool
		wantErr    error
	}{
		{name: "holder receives the event", directory: forgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", want: true},
		{name: "unapproved grant is acked as denied", directory: forgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", verdict: needs},
		{name: "non-user of the interface gets nothing", directory: forgeDirectory(), subscriber: "stranger", event: "forge.pr-changed"},
		{name: "unknown event reaches no one", directory: forgeDirectory(), subscriber: "deploy", event: "git.other"},
		{name: "provider off delivers nothing", directory: offDirectory(), subscriber: "deploy", event: "forge.pr-changed"},
		{name: "an engine name reaches anyone", directory: forgeDirectory(), subscriber: "stranger", event: "folder.changed", want: true},
		{name: "the provider receives its own event", directory: forgeDirectory(), subscriber: "git", event: "forge.pr-changed", verdict: needs, want: true},
		{name: "an extension receives names under its own id", directory: forgeDirectory(), subscriber: "deploy", event: "deploy.done", want: true},
		{name: "another extension's prefix is not its own", directory: forgeDirectory(), subscriber: "deploy", event: "git.pushed"},
		{name: "an id that merely starts the name is not a prefix", directory: forgeDirectory(), subscriber: "dep", event: "deploy.done"},
		{name: "a declared name needs the grant even under the subscriber's id", directory: prefixedDirectory(), subscriber: "deploy", event: "deploy.done", verdict: needs},
		{name: "store failure surfaces", directory: forgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", verdict: broken, wantErr: broken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants := fakeGrants{verdicts: map[string]error{"use:" + forge: tt.verdict}}
			served := interop.NewServed(tt.directory, grants, &fakeProviders{})

			got, err := served.Admits(context.Background(), tt.subscriber, tt.event)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}

func prefixedDirectory() fakeDirectory {
	declared := forgeDirectory()
	declared.provisions[0].Events = []registry.Event{{Name: "deploy.done"}}
	return declared
}
