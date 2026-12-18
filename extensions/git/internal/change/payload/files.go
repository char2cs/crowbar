package payload

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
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

func ChangedFiles(summaries []diff.Summary) (files []File) {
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

func statusOf(status diff.FileStatus) string {
	if status == diff.StatusUntracked {
		return statusAdded
	}
	return string(status)
}

func signatureOf(summary diff.Summary) string {
	return fmt.Sprintf(signatureFormat, kindOf(summary.Status), summary.OldPath, summary.Additions, summary.Deletions)
}

func kindOf(status diff.FileStatus) string {
	switch status {
	case diff.StatusAdded, diff.StatusUntracked:
		return kindAdded
	case diff.StatusDeleted:
		return kindDeleted
	case diff.StatusRenamed:
		return kindRenamed
	default:
		return kindModified
	}
}

func UncommittedPaths(summaries []diff.Summary) (paths []string) {
	paths = []string{}
	for _, summary := range summaries {
		if summary.Uncommitted {
			paths = append(paths, summary.Path)
		}
	}
	return paths
}
