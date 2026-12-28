package toolcheck

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

const (
	factsTitle       = "Programs"
	labelGit         = "Git"
	labelGitHubCLI   = "GitHub CLI"
	labelGitLabCLI   = "GitLab CLI"
	textSignedIn     = "Signed in"
	textSignedOut    = "Signed out"
	textInstalled    = "Installed"
	textNotInstalled = "Not installed"
	textNotFound     = "Not found"
	noteInstallGit   = "Install it from git-scm.com"
	noteSignIn       = "Run %s auth login"
	noteOptional     = "Optional. Adds %s features."
	forgeNameGitHub  = "GitHub"
	forgeNameGitLab  = "GitLab"
	versionRunes     = "0123456789."
)

func gitFact(report toolReport) Fact {
	if !report.installed {
		return Fact{Label: labelGit, Value: textNotFound, Tone: view.ToneNegative, Note: noteInstallGit}
	}
	version := report.version
	if version == "" {
		version = textInstalled
	}
	return Fact{Label: labelGit, Value: version, Tone: view.TonePositive}
}

func versionNumber(output string) string {
	text := strings.TrimPrefix(strings.TrimSpace(output), gitVersionPrefix)
	end := 0
	for end < len(text) && strings.IndexByte(versionRunes, text[end]) >= 0 {
		end++
	}
	return strings.Trim(text[:end], ".")
}

func cliFact(
	tool string,
	report toolReport,
) Fact {
	label, forge := labelGitHubCLI, forgeNameGitHub
	if tool == run.ToolGlab {
		label, forge = labelGitLabCLI, forgeNameGitLab
	}
	if report.authed {
		return Fact{Label: label, Value: textSignedIn, Tone: view.TonePositive}
	}
	if report.installed {
		return Fact{Label: label, Value: textSignedOut, Tone: view.ToneWarning, Note: fmt.Sprintf(noteSignIn, tool)}
	}
	return Fact{Label: label, Value: textNotInstalled, Tone: view.ToneNeutral, Note: fmt.Sprintf(noteOptional, forge)}
}
