package input

import (
	"context"
)

type Clicks interface {
	Click(ctx context.Context, target, button string, count int) error
}
