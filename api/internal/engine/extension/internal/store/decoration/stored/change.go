package stored

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"

type Change struct {
	Changed []ChangedEntry `json:"changed"`
	Removed []subject.Key  `json:"removed"`
}
