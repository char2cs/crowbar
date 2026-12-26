package naming

import (
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func BannedName(pkg *source.Package) []finding.Finding {
	return bannedNameCheck(pkg)
}

func PackageName(pkg *source.Package) []finding.Finding {
	return packageNameCheck(pkg)
}

func Stutter(pkg *source.Package) []finding.Finding {
	return stutterCheck(pkg)
}

func ImportShadow(file *source.File) []finding.Finding {
	return importShadowCheck(file)
}
