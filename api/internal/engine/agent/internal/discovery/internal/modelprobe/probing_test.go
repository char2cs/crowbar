package modelprobe_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
)

func TestNewProber_ABareProberHasBothRoles(t *testing.T) {
	prober := modelprobe.NewProber(nil, modelshape.Paths{}, nil)

	assert.NotNil(t, prober.Models)
	assert.NotNil(t, prober.Manifests)
	_, err := prober.ProbeManifest(context.Background(), nil, nil, "", 0)
	assert.Error(t, err)
}
