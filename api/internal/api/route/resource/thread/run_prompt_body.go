package thread

import usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"

type runPromptBody struct {
	Text            string  `json:"text"`
	ClientRequestID string  `json:"clientRequestId"`
	RetryOf         string  `json:"retryOf"`
	Provider        string  `json:"provider"`
	Model           *string `json:"model"`
	Effort          *string `json:"effort"`
}

func (b runPromptBody) selection() (
	selection *usecase.SendSelection,
) {
	if b.Model == nil && b.Effort == nil {
		return nil
	}
	return &usecase.SendSelection{Model: valueOf(b.Model), Effort: valueOf(b.Effort)}
}

func valueOf(
	text *string,
) string {
	if text == nil {
		return ""
	}
	return *text
}
