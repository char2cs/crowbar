package command

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/store"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

func Revoke(
	ctx context.Context,
	clients store.Clients,
	id string,
	at time.Time,
) error {
	err := clients.Update(ctx, id, func(c *domainclient.Client) {
		c.RevokedAt = &at
	})
	if err != nil {
		return fmt.Errorf("repository/client: revoke: %w", err)
	}
	return nil
}
