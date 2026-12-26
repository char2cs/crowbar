package layout

import (
	"fmt"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	fileSizeRule    = 44
	maxFileLines    = 500
	fileSizeMessage = "file has %d non-blank lines; the ceiling is %d"
)

func fileSizeCheck(file *source.File) []finding.Finding {
	if file.IsTest() || file.Lines <= maxFileLines {
		return nil
	}
	message := fmt.Sprintf(fileSizeMessage, file.Lines, maxFileLines)
	return []finding.Finding{file.Finding(file.AST.Name.Pos(), fileSizeRule, message)}
}
