package gorule

import (
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func Run(packages []*source.Package) (findings []finding.Finding) {
	for _, pkg := range packages {
		findings = append(findings, inspect(pkg)...)
	}
	slices.SortFunc(findings, finding.Compare)
	return findings
}

func inspect(pkg *source.Package) (findings []finding.Finding) {
	for _, rule := range packageRules() {
		findings = append(findings, rule(pkg)...)
	}
	for _, file := range pkg.Files {
		findings = append(findings, inspectFile(file)...)
	}
	return findings
}

func inspectFile(file *source.File) (findings []finding.Finding) {
	for _, rule := range fileRules() {
		findings = append(findings, rule(file)...)
	}
	return findings
}

func packageRules() []PackageRule {
	return []PackageRule{
		Sentinel,
		Constructor,
		StatelessType,
		PackageName,
		BannedName,
		Stutter,
		MissingTest,
		OrphanTest,
	}
}

func fileRules() []FileRule {
	return []FileRule{
		Params,
		Depth,
		Else,
		NamedReturn,
		Condition,
		Comment,
		TypeFile,
		InitFunc,
		PackageVar,
		Context,
		PanicCall,
		BoolParam,
		BigInterface,
		FileSize,
	}
}
