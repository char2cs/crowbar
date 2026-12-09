package forge

import "fmt"

func gitLine(report toolReport) StatusLine {
	if !report.installed {
		return StatusLine{Tone: ToneNegative, Text: textGitMissing}
	}
	version := report.version
	if version == "" {
		version = textInstalled
	}
	return StatusLine{Tone: TonePositive, Text: version}
}

func cliLine(
	tool string,
	report toolReport,
) StatusLine {
	if report.authed {
		return StatusLine{Tone: TonePositive, Text: textAuthenticated}
	}
	if report.installed {
		return StatusLine{Tone: ToneWarning, Text: fmt.Sprintf(textSignedOut, tool)}
	}
	return StatusLine{Tone: ToneWarning, Text: fmt.Sprintf(textNotInstalled, forgeName(tool))}
}

func forgeName(tool string) string {
	if tool == toolGlab {
		return forgeNameGitLab
	}
	return forgeNameGitHub
}
