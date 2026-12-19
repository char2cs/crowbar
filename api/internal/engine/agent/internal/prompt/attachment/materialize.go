package attachment

import (
	"os"
	"path/filepath"
	"strings"
)

func Materialize(
	durableDir string,
	threadID string,
	text string,
) string {
	refs := findRefs(threadID, text)
	out := text
	done := make(map[string]bool, len(refs))
	for _, ref := range refs {
		if done[ref.logical] {
			continue
		}
		done[ref.logical] = true
		out = replaceWithStored(out, ref, durableDir)
	}
	return out
}

func replaceWithStored(
	text string,
	ref ref,
	durableDir string,
) string {
	if filepath.Base(ref.fileName) != ref.fileName {
		return text
	}
	dest := filepath.Join(durableDir, ref.fileName)
	if _, err := os.Stat(dest); err != nil {
		return text
	}
	return strings.ReplaceAll(text, ref.logical, filepath.ToSlash(dest))
}
