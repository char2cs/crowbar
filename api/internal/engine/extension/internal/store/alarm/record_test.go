package alarm_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/alarm"
)

func TestRecord_HasItsOwnTable(t *testing.T) {
	assert.Equal(t, "extension_alarms", alarm.Record{}.TableName())
}
