//go:build !testhooks

package internal

import (
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/option"
)

func bindExpiredLeases(
	_ func(count option.ExpiredLeases),
	_ operation.Reader,
	_ option.Clock,
) {
}
