package move_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

func TestMove_LettingInARowKeepsTheOrderTheyWereDroppedIn(t *testing.T) {
	tests := []struct {
		name      string
		waits     []string
		following []string
		want      []string
	}{
		{"between it and the row below it", []string{"y", "z"}, []string{"y", "z"}, []string{"new", "y", "z"}},
		{"further down", []string{"y", "z"}, []string{"z"}, []string{"y", "new", "z"}},
		{"at the end", []string{"y"}, nil, []string{"y", "new"}},
		{"at the end below the last one", nil, nil, []string{"new"}},
		{"above it", []string{"y"}, []string{"waits", "y"}, []string{"y"}},
		{"a row that stood below it and goes above it", []string{"new", "y"}, []string{"waits", "y"}, []string{"y"}},
		{"a row that goes further down", []string{"new", "y", "z"}, []string{"z"}, []string{"y", "new", "z"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			waiting := move.Move{RequestID: "waits", Following: tc.waits}

			assert.Equal(t, tc.want, waiting.LettingIn("new", tc.following).Following)
		})
	}
}
