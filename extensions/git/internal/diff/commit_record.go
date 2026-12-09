package diff

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var errMalformed = errors.New("malformed record")

const (
	recordSeparatorByte = "\x1e"
	fieldSeparatorByte  = "\x1f"
	recordParts         = 2
	subjectLines        = 3
	metaLines           = 3
	hashLine            = 0
	shortHashLine       = 1
	subjectLine         = 2
	authorLine          = 0
	emailLine           = 1
	dateLine            = 2
)

func parseCommits(output string) (
	commits []Commit,
	err error,
) {
	commits = []Commit{}
	for record := range strings.SplitSeq(strings.TrimLeft(output, recordSeparatorByte), recordSeparatorByte) {
		record = strings.TrimSpace(record)
		if record == "" {
			continue
		}
		commit, parseErr := parseCommit(record)
		if parseErr != nil {
			return nil, fmt.Errorf("diff: log: parse records: %w", parseErr)
		}
		commits = append(commits, commit)
	}
	return commits, nil
}

func parseCommit(record string) (
	commit Commit,
	err error,
) {
	parts := strings.SplitN(record, fieldSeparatorByte, recordParts)
	if len(parts) != recordParts {
		return Commit{}, fmt.Errorf("%w: missing field separator", errMalformed)
	}
	body := strings.Split(strings.TrimRight(parts[0], lineFeed), lineFeed)
	meta := strings.Split(strings.TrimLeft(parts[1], lineFeed), lineFeed)
	if len(body) < subjectLines || len(meta) < metaLines {
		return Commit{}, fmt.Errorf("%w: too few lines", errMalformed)
	}
	date, err := time.Parse(time.RFC3339, strings.TrimSpace(meta[dateLine]))
	if err != nil {
		return Commit{}, fmt.Errorf("parse date %q: %w", meta[dateLine], err)
	}
	return Commit{
		Hash:        body[hashLine],
		ShortHash:   body[shortHashLine],
		Message:     body[subjectLine],
		Description: strings.TrimSpace(strings.Join(body[subjectLine+1:], lineFeed)),
		Author:      meta[authorLine],
		Email:       meta[emailLine],
		Date:        date,
	}, nil
}
