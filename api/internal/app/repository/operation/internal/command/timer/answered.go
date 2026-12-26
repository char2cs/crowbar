package timer

import (
	"context"
	"fmt"
	"time"
)

type answered struct {
	answers Answers
}

func Answered(
	answers Answers,
) Expirer {
	return answered{answers: answers}
}

func (a answered) Expire(
	ctx context.Context,
	_ time.Time,
) error {
	if _, err := a.answers.Expire(ctx); err != nil {
		return fmt.Errorf("repository/operation: expire answers: %w", err)
	}
	return nil
}
