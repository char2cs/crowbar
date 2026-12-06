package gorule

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	packageNameRule    = 21
	packageNameMessage = "package name %q must be a short, lowercase, singular noun without underscores"
	pluralSuffix       = "s"
	shortNameLength    = 3
	underscore         = "_"
)

func PackageName(pkg *source.Package) []finding.Finding {
	if wellNamed(pkg.Name) {
		return nil
	}
	clause := pkg.Files[0].AST.Name.Pos()
	message := fmt.Sprintf(packageNameMessage, pkg.Name)
	return []finding.Finding{pkg.Files[0].Finding(clause, packageNameRule, message)}
}

func wellNamed(name string) bool {
	lower := name == strings.ToLower(name)
	return lower && !strings.Contains(name, underscore) && !plural(name)
}

func plural(name string) bool {
	singularEndingInS := []string{"news", "status", "alias", "bus", "process", "class", "address", "access", "progress", "canvas", "focus", "corpus", "bonus", "radius", "analysis"}
	namedByDesign := []string{"paths"}
	exempt := slices.Contains(singularEndingInS, name) || slices.Contains(namedByDesign, name)
	if len(name) <= shortNameLength || exempt {
		return false
	}
	return strings.HasSuffix(name, pluralSuffix)
}
