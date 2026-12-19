package document

import (
	"github.com/char2cs/crowbar/api/internal/domain/constraint"
)

const (
	ruleOnFileWrite = "file-write"
	effectDeny      = "deny"
)

type Rule = constraint.Rule
