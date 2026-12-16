package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestThreadID_String(t *testing.T) {
	assert.Equal(t, "t1", domain.ThreadID("t1").String())
}
