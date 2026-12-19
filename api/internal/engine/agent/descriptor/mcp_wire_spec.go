package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type MCPWireSpec = spec.MCPWireSpec

const (
	WireKindJSONFile    = spec.WireKindJSONFile
	WireKindConfigFlags = spec.WireKindConfigFlags
	WireKindRelay       = spec.WireKindRelay
)
