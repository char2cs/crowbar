package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/migrate/internal/assert"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
)

func TestRecordErrorNamesTheRecordAndTheReason(t *testing.T) {
	err := record.Error{Key: "locks/repo:/a", Reason: "bad"}
	assert.RequireEqual(t, err.Error(), "migrate: hand-off record locks/repo:/a: bad")
}
