package rename

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/edit"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

const (
	titleSourceDerived = "derived"
	titleSourceAgent   = "agent"
)

func (o *Renamer) Rename(
	ctx context.Context,
	id string,
	title string,
	source string,
) error {
	if title == "" {
		return nil
	}
	record, err := o.deps.Records.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: rename %s: %w", id, err)
	}
	if skipsRename(record, source) {
		return nil
	}
	if _, err := o.deps.Records.Apply(ctx, edit.SetTitle{ThreadID: id, Title: title, Source: titleSource(source)}); err != nil {
		return fmt.Errorf("thread: rename %s: %w", id, err)
	}
	return nil
}

func skipsRename(
	record threadrecord.Record,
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
	return edit.UserTitleSource
}
