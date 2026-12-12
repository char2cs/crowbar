package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CreateRetries struct {
	threads *Threads
}

func newCreateRetries(
	threads *Threads,
) *CreateRetries {
	return &CreateRetries{threads: threads}
}

func (c *CreateRetries) Retry(
	ctx context.Context,
	id domain.ThreadID,
) error {
	_, err := c.threads.Retry(ctx, id.String())
	return err
}
