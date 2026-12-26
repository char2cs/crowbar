package stored

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type Item struct {
	Kind subject.Kind    `json:"kind"`
	Data json.RawMessage `json:"data"`
}
