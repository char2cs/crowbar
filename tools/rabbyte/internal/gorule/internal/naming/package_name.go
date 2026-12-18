package naming

import (
	"fmt"
	"path/filepath"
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

func packageNameCheck(pkg *source.Package) []finding.Finding {
	name := pkg.Name
	if wellNamed(name) {
		name = filepath.Base(pkg.Dir)
	}
	if wellNamed(name) {
		return nil
	}
	clause := pkg.Files[0].AST.Name.Pos()
	message := fmt.Sprintf(packageNameMessage, name)
	return []finding.Finding{pkg.Files[0].Finding(clause, packageNameRule, message)}
}

func wellNamed(name string) bool {
	lower := name == strings.ToLower(name)
	return lower && !strings.Contains(name, underscore) && !plural(name)
}

func plural(name string) bool {
	singularSuffixes := []string{"ss", "us", "is"}
	singularEndingInS := []string{"news", "alias", "canvas"}
	namedByDesign := []string{"paths", "flows", "hermes"}
	exempt := slices.Contains(singularEndingInS, name) || slices.Contains(namedByDesign, name)
	if len(name) <= shortNameLength || exempt {
		return false
	}
	return strings.HasSuffix(name, pluralSuffix) && !slices.ContainsFunc(singularSuffixes, func(suffix string) bool {
		return strings.HasSuffix(name, suffix)
	})
}
