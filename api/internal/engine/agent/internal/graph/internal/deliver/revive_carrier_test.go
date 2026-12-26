package deliver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/deliver"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

func TestReviveCarrier_TheChosenSelectionIsCarriedToTheDelivery(t *testing.T) {
	tests := []struct {
		name string
		in   *modelselection.Selection
		want *modelselection.Chat
	}{
		{name: "nothing chosen"},
		{
			name: "a model and effort",
			in:   &modelselection.Selection{Model: "sonnet", Effort: "high"},
			want: &modelselection.Chat{Model: "sonnet", Effort: "high"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, deliver.ChatSelection(tc.in))
		})
	}
}
