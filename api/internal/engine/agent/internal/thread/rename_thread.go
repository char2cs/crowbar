package thread

import (
	"context"
	"fmt"
)

const (
	titleSourceDerived = "derived"
	titleSourceAgent   = "agent"
)

func (t *Thread) Rename(
	ctx context.Context,
	id string,
	title string,
	source string,
) error {
	if title == "" {
		return nil
	}
	record, err := t.deps.Records.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: rename %s: %w", id, err)
	}
	if skipsRename(record, source) {
		return nil
	}
	if _, err := t.deps.Records.Apply(ctx, RecordSetTitle{ThreadID: id, Title: title, Source: titleSource(source)}); err != nil {
		return fmt.Errorf("thread: rename %s: %w", id, err)
	}
	return nil
}

func skipsRename(
	record Record,
	source string,
) bool {
	switch source {
	case titleSourceDerived:
		return record.Title != ""
	case titleSourceAgent:
		return record.TitleLocked
	}
	return false
}

func titleSource(
	source string,
) string {
	if source == titleSourceDerived || source == titleSourceAgent {
		return source
	}
	return userTitleSource
}
