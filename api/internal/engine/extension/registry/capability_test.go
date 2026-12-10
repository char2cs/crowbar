package registry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestCapabilityNames(t *testing.T) {
	tests := []struct {
		name string
		got  registry.Capability
		want string
	}{
		{name: "process", got: registry.ProcessCapability("git"), want: "process:git"},
		{name: "net", got: registry.NetCapability("example.com"), want: "net:example.com"},
		{name: "use", got: registry.UseCapability("crowbar:forge/hosting"), want: "use:crowbar:forge/hosting"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(tt.got))
		})
	}
}
