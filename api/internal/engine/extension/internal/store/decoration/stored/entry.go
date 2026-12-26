package stored

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type Entry struct {
	Key      subject.Key     `json:"key"`
	Items    json.RawMessage `json:"items"`
	Revision uint64          `json:"revision"`
}
