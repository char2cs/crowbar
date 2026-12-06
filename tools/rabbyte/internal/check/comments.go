package check

import (
	"fmt"
	"os"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/discover"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	commentRule    = 7
	commentMessage = "comments are not allowed; refactor until the code explains itself"
)

func runComments(roots []string) (
	findings []finding.Finding,
	err error,
) {
	packages, err := source.Load(roots)
	if err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	for _, pkg := range packages {
		for _, file := range pkg.Files {
			findings = append(findings, gorule.Comment(file)...)
		}
	}
	others, err := otherComments(roots)
	if err != nil {
		return nil, err
	}
	findings = append(findings, others...)
	slices.SortFunc(findings, finding.Compare)
	return findings, nil
}

func otherComments(roots []string) (
	findings []finding.Finding,
	err error,
) {
	paths, err := discover.Files(roots, supported)
	if err != nil {
		return nil, fmt.Errorf("discover: %w", err)
	}
	for _, path := range paths {
		found, err := fileComments(path)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return findings, nil
}

func supported(path string) bool {
	_, ok := lexer.For(path)
	return ok
}

func fileComments(path string) (
	findings []finding.Finding,
	err error,
) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	scan, _ := lexer.For(path)
	if discover.Generated(src) {
		return nil, nil
	}
	for _, line := range scan(src) {
		findings = append(findings, finding.Finding{Path: path, Line: line, Rule: commentRule, Message: commentMessage})
	}
	return findings, nil
}
