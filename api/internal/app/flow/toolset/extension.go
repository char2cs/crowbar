package toolset

import (
	"github.com/char2cs/crowbar/api/internal/domain/tool"
)

type Extension = tool.Server

func served(
	e Extension,
) bool {
	return e.Enabled && e.Granted && len(e.Tools) > 0
}
