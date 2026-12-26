package layout

import (
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func FileSize(file *source.File) []finding.Finding {
	return fileSizeCheck(file)
}

func TypeFile(file *source.File) []finding.Finding {
	return typeFileCheck(file)
}

func MissingTest(pkg *source.Package) []finding.Finding {
	return missingTestCheck(pkg)
}

func OrphanTest(pkg *source.Package) []finding.Finding {
	return orphanTestCheck(pkg)
}

func Snake(name string) string {
	return snake(name)
}
