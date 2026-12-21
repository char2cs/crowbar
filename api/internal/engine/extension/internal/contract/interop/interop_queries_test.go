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
			interop := interop.NewInterop(newContract(), tt.directory, approved(), &fakeProviders{})

			require.Equal(t, tt.want, interop.Available(tt.consumer, tt.iface))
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
			interop := interop.NewInterop(newContract(), tt.directory, approved(), &fakeProviders{})

			got := interop.Catalogue()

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
	needs := verdict.Denied{Denial: verdict.NeedsApproval{Grant: "use:" + forge}}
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
		{name: "store failure surfaces", directory: forgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", verdict: broken, wantErr: broken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants := fakeGrants{verdicts: map[string]error{"use:" + forge: tt.verdict}}
			interop := interop.NewInterop(newContract(), tt.directory, grants, &fakeProviders{})

			got, err := interop.Admits(context.Background(), tt.subscriber, tt.event)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}
