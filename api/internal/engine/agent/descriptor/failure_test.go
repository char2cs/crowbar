package descriptor_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestRegistryValidate_EmbeddedDescriptorHasNoRuleFailures(t *testing.T) {
	source, ok := descriptor.New("").EmbeddedSource("codex")
	require.True(t, ok)
	d, failures := descriptor.New("").Validate(source.Raw)
	require.Empty(t, failures)
	require.Equal(t, "codex", d.ID)
}

func TestRegistryValidate_UnparsableInputReportsTheParseRule(t *testing.T) {
	d, failures := descriptor.New("").Validate([]byte("id: [\n"))
	require.Nil(t, d)
	require.Len(t, failures, 1)
	require.Equal(t, "parse", failures[0].Rule)
	require.Error(t, failures[0].Err)
}
