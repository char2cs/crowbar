package thread

import (
	"testing"

	"github.com/stretchr/testify/require"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestRunPromptBodySelection(t *testing.T) {
	model, effort := "m", "high"
	tests := []struct {
		name string
		body runPromptBody
		want *usecase.SendSelection
	}{
		{name: "neither", body: runPromptBody{}},
		{name: "model alone", body: runPromptBody{Model: &model}, want: &usecase.SendSelection{Model: "m"}},
		{name: "effort alone", body: runPromptBody{Effort: &effort}, want: &usecase.SendSelection{Effort: "high"}},
		{name: "both", body: runPromptBody{Model: &model, Effort: &effort}, want: &usecase.SendSelection{Model: "m", Effort: "high"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.body.selection())
		})
	}
}
