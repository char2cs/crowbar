package frame

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"

type Capture interface {
	StoreFrame(
		name string,
		value apiframe.FrameValue,
	)
	StoreLiteral(
		field string,
		text string,
	)
	Captured() map[string]any
}
