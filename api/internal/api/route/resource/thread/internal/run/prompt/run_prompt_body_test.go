package prompt

import (
	"testing"

	"github.com/stretchr/testify/require"

	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
)

func TestRunPromptBodySelection(t *testing.T) {
	model, effort := "m", "high"
	tests := []struct {
		name string
		body runPromptBody
		want *threadprompt.SendSelection
	}{
		{name: "neither", body: runPromptBody{}},
		{name: "model alone", body: runPromptBody{Model: &model}, want: &threadprompt.SendSelection{Model: "m"}},
		{name: "effort alone", body: runPromptBody{Effort: &effort}, want: &threadprompt.SendSelection{Effort: "high"}},
		{name: "both", body: runPromptBody{Model: &model, Effort: &effort}, want: &threadprompt.SendSelection{Model: "m", Effort: "high"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.body.selection())
		})
	}
}
