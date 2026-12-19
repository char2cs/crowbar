package input

import (
	"context"
)

type Clicks interface {
	Click(ctx context.Context, target string, button string, count int) error
}
