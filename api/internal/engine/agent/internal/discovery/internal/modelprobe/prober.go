package modelprobe

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe/manifestdoc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe/modellist"
)

type Prober struct {
	modellist.Models
	manifestdoc.Manifests
}
