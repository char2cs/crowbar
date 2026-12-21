package registry_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/stretchr/testify/assert"
)

func TestNewConnsStartsEmpty(t *testing.T) {
	conns := registry.NewConns[*fakeConn]()

	_, ok := conns.Get("r1")

	assert.False(t, ok)
}
