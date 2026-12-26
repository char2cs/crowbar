package late_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
)

func TestUnbound_NamesTheMissingBind(t *testing.T) {
	assert.EqualError(t, late.ErrUnbound, "late: value is not bound")
}
