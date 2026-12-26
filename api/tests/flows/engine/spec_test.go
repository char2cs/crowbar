package engine_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestSpec_HostFlag(t *testing.T) {
	tests := []struct {
		name string
		spec engine.Spec
		want string
	}{
		{name: "default is the unix socket", want: "unix://"},
		{name: "explicit host", spec: engine.Spec{Host: "tcp://0.0.0.0:1"}, want: "tcp://0.0.0.0:1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.spec.HostFlag())
		})
	}
}
