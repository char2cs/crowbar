package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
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
			interop := contract.NewInterop(newContract(), tt.directory, approved(), &fakeProviders{})

			require.Equal(t, tt.want, interop.Available(tt.consumer, tt.iface))
		})
	}
}
