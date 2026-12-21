package port

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Waiter interface {
	Await(ctx context.Context, id string, limit time.Duration) ([]byte, error)
	Pending(owner extension.ID, timeout time.Duration, onTimeout []byte, topic string) string
	List(owner extension.ID, topic string) (ids []string)
}
