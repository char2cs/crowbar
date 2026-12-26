package lease

import "context"

type Hold interface {
	Release()
	Outside(
		park context.Context,
		wait func() error,
	) error
}
