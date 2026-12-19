package payload

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
)

const (
	statusAdded     = "added"
	kindAdded       = "A"
	kindDeleted     = "D"
	kindRenamed     = "R"
	kindModified    = "M"
	signatureFormat = "%s|%s|%d|%d"
	noCount         = 0
)

func ChangedFiles(summaries []summary.Summary) (files []File) {
	files = make([]File, 0, len(summaries))
	for _, summary := range summaries {
		files = append(files, File{
			Path:      summary.Path,
			Status:    statusOf(summary.Status),
			Added:     max(summary.Additions, noCount),
			Deleted:   max(summary.Deletions, noCount),
			Signature: signatureOf(summary),
		})
	}
	return files
}

func statusOf(status summary.FileStatus) string {
	if status == summary.StatusUntracked {
		return statusAdded
	}
	return string(status)
}

func signatureOf(summary summary.Summary) string {
	return fmt.Sprintf(signatureFormat, kindOf(summary.Status), summary.OldPath, summary.Additions, summary.Deletions)
}

func kindOf(status summary.FileStatus) string {
	switch status {
	case summary.StatusAdded, summary.StatusUntracked:
		return kindAdded
	case summary.StatusDeleted:
		return kindDeleted
	case summary.StatusRenamed:
		return kindRenamed
	default:
		return kindModified
	}
}

func UncommittedPaths(summaries []summary.Summary) (paths []string) {
	paths = []string{}
	for _, summary := range summaries {
		if summary.Uncommitted {
			paths = append(paths, summary.Path)
		}
	}
	return paths
}
