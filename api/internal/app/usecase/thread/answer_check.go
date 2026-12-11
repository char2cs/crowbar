package thread

const (
	maxReasonBytes  = 4 << 10
	maxContentBytes = 64 << 10
)

func checkAnswer(
	req AnswerRequest,
) error {
	if err := requireThread(req.Thread); err != nil {
		return err
	}
	if req.Choice == "" {
		return ErrChoiceRequired
	}
	if len(req.Options) == 0 {
		return ErrOptionsRequired
	}
	if len(req.Reason) > maxReasonBytes {
		return ErrReasonTooLong
	}
	if len(req.Content) > maxContentBytes {
		return ErrContentTooLong
	}
	return nil
}
