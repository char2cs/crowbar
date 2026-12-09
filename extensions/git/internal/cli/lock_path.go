package cli

import "strings"

const (
	indexLockFailure = "index.lock': File exists"
	lockPathPrefix   = "Unable to create '"
	lockPathSuffix   = ".lock"
	quote            = "'"
)

func isIndexLockFailure(result Result) bool {
	return result.ExitCode != 0 && strings.Contains(result.Stderr, indexLockFailure)
}

func lockPath(result Result) string {
	rest := result.Stderr
	for {
		_, after, found := strings.Cut(rest, lockPathPrefix)
		if !found {
			return ""
		}
		candidate, remainder, closed := strings.Cut(after, quote)
		if closed && strings.HasSuffix(candidate, lockPathSuffix) {
			return candidate
		}
		rest = remainder
	}
}
