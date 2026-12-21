package structurerule

import (
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

const bucketMessage = "folder name is a bucket, name it after what it holds"

func bucketFinding(dir string) []finding.Finding {
	if !slices.Contains(bucketNames(), filepath.Base(dir)) {
		return nil
	}
	return []finding.Finding{{Path: dir, Line: firstLine, Rule: folderRule, Message: bucketMessage}}
}

func bucketNames() []string {
	return []string{
		"role", "roles", "impl", "util", "utils", "helper", "helpers",
		"common", "misc", "base", "generic", "stuff", "sub", "other",
	}
}
