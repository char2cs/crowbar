package prompt

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type Offers interface {
	Models(
		d *descriptor.Descriptor,
	) []string
	Efforts(
		d *descriptor.Descriptor,
		model string,
	) []string
}
