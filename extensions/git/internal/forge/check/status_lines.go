package check

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/tile"
)

func gitLine(report toolReport) StatusLine {
	if !report.installed {
		return StatusLine{Tone: tile.ToneNegative, Text: textGitMissing}
	}
	version := report.version
	if version == "" {
		version = textInstalled
	}
	return StatusLine{Tone: tile.TonePositive, Text: version}
}

func cliLine(
	tool string,
	report toolReport,
) StatusLine {
	if report.authed {
		return StatusLine{Tone: tile.TonePositive, Text: textAuthenticated}
	}
	if report.installed {
		return StatusLine{Tone: tile.ToneWarning, Text: fmt.Sprintf(textSignedOut, tool)}
	}
	return StatusLine{Tone: tile.ToneWarning, Text: fmt.Sprintf(textNotInstalled, forgeName(tool))}
}

func forgeName(tool string) string {
	if tool == run.ToolGlab {
		return forgeNameGitLab
	}
	return forgeNameGitHub
}
