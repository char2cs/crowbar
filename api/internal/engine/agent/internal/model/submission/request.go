package submission

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Request[D any] struct {
	Record record.Record
	ID     string
	Text   string
	Lead   string
	Live   model.Runner
	Target Target[D]
}
