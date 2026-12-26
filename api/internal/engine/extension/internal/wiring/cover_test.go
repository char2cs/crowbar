package wiring_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/wiring"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
)

func TestCoverIsBuiltFromThePorts(t *testing.T) {
	ports := wire.Ports{Registry: registry.New(nil, nil, nil)}

	require.NotNil(t, wiring.Cover(ports))
}
