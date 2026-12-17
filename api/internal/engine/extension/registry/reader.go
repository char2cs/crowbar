package registry

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"

type Reader = contribution.Reader

func NewReader(
	packages Package,
) *Reader {
	return contribution.NewReader(packages)
}
