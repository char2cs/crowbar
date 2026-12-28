package toolcheck

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

const (
	textAuthenticated = "Authenticated"
	textInstalled     = "Installed"
	textGitMissing    = "Not found — install from git-scm.com"
	textSignedOut     = "Not signed in — run: %s auth login"
	textNotInstalled  = "Not installed — optional, enables %s features"
	forgeNameGitHub   = "GitHub"
	forgeNameGitLab   = "GitLab"
)

func gitLine(report toolReport) StatusLine {
	if !report.installed {
		return StatusLine{Tone: view.ToneNegative, Text: textGitMissing}
	}
	version := report.version
	if version == "" {
		version = textInstalled
	}
	return StatusLine{Tone: view.TonePositive, Text: version}
}

func cliLine(
	tool string,
	report toolReport,
) StatusLine {
	if report.authed {
		return StatusLine{Tone: view.TonePositive, Text: textAuthenticated}
	}
	if report.installed {
		return StatusLine{Tone: view.ToneWarning, Text: fmt.Sprintf(textSignedOut, tool)}
	}
	return StatusLine{Tone: view.ToneWarning, Text: fmt.Sprintf(textNotInstalled, forgeName(tool))}
}

func forgeName(tool string) string {
	if tool == run.ToolGlab {
		return forgeNameGitLab
	}
	return forgeNameGitHub
}
