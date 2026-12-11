package operation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (u *usecase) Retry(
	ctx context.Context,
	space string,
	folder string,
) error {
	if space == "" || folder == "" {
		return problem.New(problem.InvalidArgument, "space and folder are required")
	}
	if err := u.retrier.Run(ctx, space, folder); err != nil {
		return fmt.Errorf("usecase/operation: retry %s: %w", folder, err)
	}
	return nil
}
