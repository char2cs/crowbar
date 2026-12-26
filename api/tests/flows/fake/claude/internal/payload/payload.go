package payload

import "maps"

type Payload map[string]any

func (p Payload) With(
	extra Payload,
) (
	merged Payload,
) {
	merged = Payload{}
	maps.Copy(merged, p)
	maps.Copy(merged, extra)
	return merged
}
