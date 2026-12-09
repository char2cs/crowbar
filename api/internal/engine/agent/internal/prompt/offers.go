package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type Offers interface {
	Models(
		d *mapping.AliasDescriptor,
	) []string
	Efforts(
		d *mapping.AliasDescriptor,
		model string,
	) []string
}
