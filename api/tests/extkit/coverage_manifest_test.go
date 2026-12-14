package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestCoverageRejectsAManifestItCannotParse(t *testing.T) {
	sample := writeSample(t, "contributes: [not, a, map]\n", "", "")
	require.ErrorContains(t, extkit.Coverage(fullWit(t), []string{sample}), "load sample")
}
