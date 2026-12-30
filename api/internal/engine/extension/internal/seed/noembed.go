//go:build !gitBundle

package seed

import (
	"embed"

	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
)

func Embedded() (
	carried bundle.Bundle,
	err error,
) {
	return Read("", embed.FS{})
}
