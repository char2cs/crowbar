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
	for _, fileSummary := range summaries {
		files = append(files, File{
			Path:      fileSummary.Path,
			Status:    statusOf(fileSummary.Status),
			Added:     max(fileSummary.Additions, noCount),
			Deleted:   max(fileSummary.Deletions, noCount),
			Signature: signatureOf(fileSummary),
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

func signatureOf(fileSummary summary.Summary) string {
	return fmt.Sprintf(signatureFormat, kindOf(fileSummary.Status), fileSummary.OldPath, fileSummary.Additions, fileSummary.Deletions)
}

func kindOf(status summary.FileStatus) string {
	switch status {
	case summary.StatusAdded, summary.StatusUntracked:
		return kindAdded
	case summary.StatusDeleted:
		return kindDeleted
	case summary.StatusRenamed:
		return kindRenamed
	case summary.StatusModified:
	}
	return kindModified
}

func UncommittedPaths(summaries []summary.Summary) (paths []string) {
	paths = []string{}
	for _, fileSummary := range summaries {
		if fileSummary.Uncommitted {
			paths = append(paths, fileSummary.Path)
		}
	}
	return paths
}
