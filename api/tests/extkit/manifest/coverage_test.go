package manifest_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/coverage"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/stretchr/testify/require"
)

func TestCoverageRejectsAManifestItCannotParse(t *testing.T) {
	sample := fixture.WriteSample(t, "contributes: [not, a, map]\n", "", "")
	require.ErrorContains(t, coverage.Coverage(fixture.FullWit(t), []string{sample}), "load sample")
}
