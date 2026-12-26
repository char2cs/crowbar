package api

import (
	"regexp"
)

func envNamePattern() *regexp.Regexp {
	return regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
}

func namePattern() *regexp.Regexp {
	return regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
}

func pathPattern() *regexp.Regexp {
	return regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.\[\]]*$`)
}

func headerNamePattern() *regexp.Regexp {
	return regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")
}

func placeholderPattern() *regexp.Regexp {
	return regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_.]*)\}`)
}

func requestInputs() []string {
	return []string{"prompt", "message", "text", "session_id", "cwd", "model", "effort", "ask_id", "call_id"}
}
