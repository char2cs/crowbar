package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestQuietNeverReportsAThreadWorking(t *testing.T) {
	for _, id := range []thread.ID{"a", "b", ""} {
		assert.False(t, rule.Quiet(rule.Never).IsWorking(id))
	}
}
