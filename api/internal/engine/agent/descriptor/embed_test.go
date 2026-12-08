package descriptor_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestEmbeddedDescriptors_ShipThreeProviders(t *testing.T) {
	reports, err := descriptor.New("").ValidateAll()
	require.NoError(t, err)
	ids := make([]string, 0, len(reports))
	for _, report := range reports {
		ids = append(ids, report.ID)
	}
	require.Equal(t, []string{"claude", "codex", "hermes"}, ids)
}
