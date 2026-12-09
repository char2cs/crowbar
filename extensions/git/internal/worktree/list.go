package worktree

import "strings"

const (
	worktreeLinePrefix = "worktree "
	headLinePrefix     = "HEAD "
	branchLinePrefix   = "branch refs/heads/"
	prunableLine       = "prunable"
)

func (s *Service) List(repo string) (
	entries []Entry,
	err error,
) {
	result, err := s.require("worktree list", repo, 0, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	return parseList(result.Stdout), nil
}

func parseList(output string) (entries []Entry) {
	var current Entry
	for line := range strings.SplitSeq(strings.TrimSpace(output), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			current = applyLine(current, line)
			continue
		}
		entries = appendEntry(entries, current)
		current = Entry{}
	}
	return appendEntry(entries, current)
}

func appendEntry(
	entries []Entry,
	entry Entry,
) []Entry {
	if entry.Path == "" {
		return entries
	}
	return append(entries, entry)
}

func applyLine(
	entry Entry,
	line string,
) Entry {
	if path, found := strings.CutPrefix(line, worktreeLinePrefix); found {
		entry.Path = path
		return entry
	}
	if head, found := strings.CutPrefix(line, headLinePrefix); found {
		entry.Head = head
		return entry
	}
	if branch, found := strings.CutPrefix(line, branchLinePrefix); found {
		entry.Branch = branch
		return entry
	}
	if line == prunableLine || strings.HasPrefix(line, prunableLine+" ") {
		entry.Prunable = true
	}
	return entry
}
