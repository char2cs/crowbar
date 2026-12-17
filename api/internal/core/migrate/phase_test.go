package migrate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPhase_String(t *testing.T) {
	assert.Equal(t, "pre-open", PreOpen.String())
	assert.Equal(t, "post-open", PostOpen.String())
	assert.Equal(t, "phase(0)", Phase(0).String())
}
