package provider_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew_TheBuiltServiceAnswersFromItsCatalog(t *testing.T) {
	assert.Empty(t, newService().Models(claudeID))
}
