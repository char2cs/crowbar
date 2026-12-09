package migrate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
)

func TestRecordErrorNamesTheRecordAndTheReason(t *testing.T) {
	err := migrate.RecordError{Key: "locks/repo:/a", Reason: "bad"}
	requireEqual(t, err.Error(), "migrate: hand-off record locks/repo:/a: bad")
}
