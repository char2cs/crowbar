package gate

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Gate interface {
	Write(
		id extension.ID,
		write func() error,
	) error

	Clear(
		cleanup func() error,
	) error
}
