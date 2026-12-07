package manifest_test

import (
	"testing"
)

func TestValidateSchedule(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "interval below one minute", old: "every: 1m, while", replacement: "every: 59s, while", key: "schedule[0].every"},
		{name: "interval not a duration", old: "every: 1m, while", replacement: "every: soon, while", key: "schedule[0].every"},
		{name: "unknown condition", old: "id: pr-sweep,    every: 5m, while: space-open", replacement: "id: pr-sweep,    every: 5m, while: always", key: "schedule[1].while"},
		{name: "entry id with space", old: "{ id: forge-poll,", replacement: `{ id: "forge poll",`, key: "schedule[0].id"},
		{name: "entry repeated", old: "{ id: pr-sweep,", replacement: "{ id: forge-poll,", key: "schedule"},
	})
}
