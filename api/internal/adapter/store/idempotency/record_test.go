package idempotency_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/idempotency"
)

func TestRecordKeepsItsTableName(t *testing.T) {
	assert.Equal(t, "idempotency_records", idempotency.Record{}.TableName())
}
