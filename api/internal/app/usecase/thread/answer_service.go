package thread

import (
	"context"
	"fmt"
)

type answerService struct {
	answerer Answerer
}

func (s *answerService) Answer(
	ctx context.Context,
	req AnswerRequest,
) error {
	if err := checkAnswer(req); err != nil {
		return fmt.Errorf("thread: answer: %w", err)
	}
	err := s.answerer.Answer(ctx, req.Thread, req.Choice, req.Options, req.Reason, req.Content)
	if err != nil {
		return fmt.Errorf("thread: answer %s: %w", req.Thread, err)
	}
	return nil
}

func (s *answerService) AnswerTerminalWait(
	ctx context.Context,
	id string,
	answerID string,
) error {
	if err := requireThread(id); err != nil {
		return fmt.Errorf("thread: answer terminal wait: %w", err)
	}
	if answerID == "" {
		return fmt.Errorf("thread: answer terminal wait: %w", ErrAnswerRequired)
	}
	if err := s.answerer.AnswerTerminalWait(ctx, id, answerID); err != nil {
		return fmt.Errorf("thread: answer terminal wait %s: %w", id, err)
	}
	return nil
}
