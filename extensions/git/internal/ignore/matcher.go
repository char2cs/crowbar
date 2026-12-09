package ignore

import (
	"path"
	"strings"
)

const anyDirs = "**"

func ignored(
	patterns []string,
	rel string,
) bool {
	hit := false
	for _, pattern := range patterns {
		negated := strings.HasPrefix(pattern, negationMark)
		if matchesDir(strings.TrimPrefix(pattern, negationMark), rel) {
			hit = !negated
		}
	}
	return hit
}

func matchesDir(
	pattern string,
	rel string,
) bool {
	pattern = strings.TrimSuffix(pattern, rootMark)
	if strings.Contains(pattern, rootMark) {
		return matchSegments(
			strings.Split(strings.TrimPrefix(pattern, rootMark), rootMark),
			strings.Split(rel, rootMark),
		)
	}
	matched, err := path.Match(pattern, path.Base(rel))
	return err == nil && matched
}

func matchSegments(
	pattern []string,
	segments []string,
) bool {
	if len(pattern) == 0 {
		return len(segments) == 0
	}
	if pattern[0] != anyDirs {
		return matchSegment(pattern, segments)
	}
	if len(pattern) == 1 {
		return len(segments) > 0
	}
	for skip := range len(segments) + 1 {
		if matchSegments(pattern[1:], segments[skip:]) {
			return true
		}
	}
	return false
}

func matchSegment(
	pattern []string,
	segments []string,
) bool {
	if len(segments) == 0 {
		return false
	}
	matched, err := path.Match(pattern[0], segments[0])
	return err == nil && matched && matchSegments(pattern[1:], segments[1:])
}
