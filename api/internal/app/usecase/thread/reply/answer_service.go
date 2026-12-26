package reply

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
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
	if err := threadargument.RequireThread(id); err != nil {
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

const (
	maxReasonBytes  = 4 << 10
	maxContentBytes = 64 << 10
)

func checkAnswer(
	req AnswerRequest,
) error {
	if err := threadargument.RequireThread(req.Thread); err != nil {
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

func New(
	answerer Answerer,
) Answers {
	return &answerService{answerer: answerer}
}
