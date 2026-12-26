package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
)

func TestCatalogPipelineSpec_EffectiveDetailConcurrency(t *testing.T) {
	testCases := []struct {
		name     string
		declared int
		want     int
	}{
		{"unset falls back to the default", 0, catalog.DefaultCatalogDetailConcurrency},
		{"declared wins", 1, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			pipeline := catalog.PipelineSpec{DetailConcurrency: testCase.declared}

			assert.Equal(t, testCase.want, pipeline.EffectiveDetailConcurrency())
		})
	}
}
