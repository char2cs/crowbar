package risk

import (
	"fmt"
	"strings"
)

const (
	uncommittedNoun = "uncommitted file"
	unmergedNoun    = "unmerged commit"
	summarySplit    = " · "
)

type Risk struct {
	UncommittedFiles int `json:"uncommittedFiles"`
	UnmergedCommits  int `json:"unmergedCommits"`
}

func (r Risk) Lost() bool {
	return r.UncommittedFiles > 0 || r.UnmergedCommits > 0
}

func (r Risk) Plus(other Risk) Risk {
	return Risk{
		UncommittedFiles: r.UncommittedFiles + other.UncommittedFiles,
		UnmergedCommits:  r.UnmergedCommits + other.UnmergedCommits,
	}
}

func (r Risk) Summary() string {
	var parts []string
	if r.UncommittedFiles > 0 {
		parts = append(parts, counted(r.UncommittedFiles, uncommittedNoun))
	}
	if r.UnmergedCommits > 0 {
		parts = append(parts, counted(r.UnmergedCommits, unmergedNoun))
	}
	return strings.Join(parts, summarySplit)
}

func counted(
	count int,
	noun string,
) string {
	if count == 1 {
		return fmt.Sprintf("%d %s", count, noun)
	}
	return fmt.Sprintf("%d %ss", count, noun)
}
