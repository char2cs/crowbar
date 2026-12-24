package timer

import (
	"context"
	"fmt"
	"time"
)

type Answered struct {
	Answers Answers
}

func (a Answered) Expire(
	ctx context.Context,
	_ time.Time,
) error {
	if _, err := a.Answers.Expire(ctx); err != nil {
		return fmt.Errorf("repository/operation: expire answers: %w", err)
	}
	return nil
}
