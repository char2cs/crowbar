package gorule

import (
	"fmt"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/design"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/flow"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/layout"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/naming"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/rule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/state"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func Run(packages []*source.Package) (
	findings []finding.Finding,
	err error,
) {
	findings, err = signature.BoolParams(packages)
	if err != nil {
		return nil, fmt.Errorf("bool params: %w", err)
	}
	for _, pkg := range packages {
		findings = append(findings, inspect(pkg)...)
	}
	return finding.Unique(findings), nil
}

func inspect(pkg *source.Package) (findings []finding.Finding) {
	for _, check := range packageRules() {
		findings = append(findings, check(pkg)...)
	}
	for _, file := range pkg.Files {
		findings = append(findings, inspectFile(file)...)
	}
	return findings
}

func inspectFile(file *source.File) (findings []finding.Finding) {
	for _, check := range fileRules() {
		findings = append(findings, check(file)...)
	}
	return findings
}

func packageRules() (rules []rule.PackageRule) {
	rules = append(rules, design.PackageRules()...)
	rules = append(rules, naming.PackageRules()...)
	return append(rules, layout.PackageRules()...)
}

func fileRules() (rules []rule.FileRule) {
	rules = append(rules, signature.FileRules()...)
	rules = append(rules, flow.FileRules()...)
	rules = append(rules, state.FileRules()...)
	rules = append(rules, naming.FileRules()...)
	rules = append(rules, layout.FileRules()...)
	return append(rules, Comment)
}
