package document

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
)

const (
	ruleOnFileWrite = "file-write"
	effectDeny      = "deny"
)

type Rule = ignore.Rule
