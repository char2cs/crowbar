package threadfix_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/threadfix"
)

func TestNewRecordedThreads_StartsEmpty(t *testing.T) {
	assert.Empty(t, threadfix.NewRecordedThreads().Threads)
}
