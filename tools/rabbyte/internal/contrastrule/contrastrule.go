package contrastrule

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

const (
	contrastRule   = 0
	cssSuffix      = ".css"
	minimumRatio   = 4.5
	unparsedFormat = "%s %s: %s is not a color the check can read"
	lowFormat      = "%s %s: contrast %.2f against %s is below %.1f"
)

func Run(roots []string) (
	findings []finding.Finding,
	err error,
) {
	paths, err := walk.Files(roots, walk.Suffix(cssSuffix))
	if err != nil {
		return nil, fmt.Errorf("contrast: %w", err)
	}
	for _, path := range paths {
		found, err := judgeFile(path)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return finding.Unique(findings), nil
}

func judgeFile(path string) (
	findings []finding.Finding,
	err error,
) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("contrast: %w", err)
	}
	light, dark, found := parseScopes(string(data))
	if !found {
		return nil, nil
	}
	findings = append(findings, judgeTheme(path, "light", light, lightPairs(light))...)
	return append(findings, judgeTheme(path, "dark", dark, darkPairs(dark))...), nil
}

func judgeTheme(
	path string,
	theme string,
	themeScope *scope,
	pairs []pair,
) (findings []finding.Finding) {
	for _, candidate := range pairs {
		message := verdict(themeScope, theme, candidate)
		if message != "" {
			line := themeScope.line(candidate.foreground)
			findings = append(findings, finding.Finding{Path: path, Line: line, Rule: contrastRule, Message: message})
		}
	}
	return findings
}

func verdict(
	themeScope *scope,
	theme string,
	candidate pair,
) string {
	foreground, foregroundOK := themeScope.color(candidate.foreground)
	background, backgroundOK := themeScope.color(candidate.background)
	if !foregroundOK || !backgroundOK {
		return fmt.Sprintf(unparsedFormat, theme, candidate.label, unreadable(candidate, foregroundOK))
	}
	ratio := foreground.contrast(background)
	if ratio >= minimumRatio {
		return ""
	}
	return fmt.Sprintf(lowFormat, theme, candidate.label, ratio, candidate.background, minimumRatio)
}

func unreadable(
	candidate pair,
	foregroundOK bool,
) string {
	if foregroundOK {
		return candidate.background
	}
	return candidate.foreground
}
