package inject

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/inject/credential"
)

type Service struct {
	credential.Verifier
	credential.Minter
	Applier
}
