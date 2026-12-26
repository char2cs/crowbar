package structurerule

import (
	"path/filepath"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

const (
	internalName = "internal"
	maxInternal  = 3
	depthMessage = "more than 3 internal levels: split the parent into named siblings"
)

func depthFinding(
	dir string,
	internals int,
) []finding.Finding {
	if filepath.Base(dir) != internalName || internals != maxInternal+1 {
		return nil
	}
	return []finding.Finding{{Path: dir, Line: firstLine, Rule: folderRule, Message: depthMessage}}
}
