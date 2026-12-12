package document

import "github.com/char2cs/crowbar/api/internal/domain"

const (
	ruleOnFileWrite = "file-write"
	effectDeny      = "deny"
)

type Rule = domain.ConstraintRule
