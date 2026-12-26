package naming

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	bannedNameRule    = 22
	bannedNameMessage = "package name %q says nothing; name it for what it provides"
)

func bannedNameCheck(pkg *source.Package) []finding.Finding {
	banned := []string{"util", "utils", "common", "helper", "helpers", "base", "misc", "shared"}
	if !slices.Contains(banned, pkg.Name) {
		return nil
	}
	clause := pkg.Files[0].AST.Name.Pos()
	message := fmt.Sprintf(bannedNameMessage, pkg.Name)
	return []finding.Finding{pkg.Files[0].Finding(clause, bannedNameRule, message)}
}
