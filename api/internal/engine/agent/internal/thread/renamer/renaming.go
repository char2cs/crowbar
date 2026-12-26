package renamer

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"
)

type renaming struct {
	deps Deps
}

func New(
	deps Deps,
) Renamer {
	return &renaming{deps: deps}
}

const (
	titleSourceDerived = "derived"
	titleSourceAgent   = "agent"
)

func (o *renaming) Rename(
	ctx context.Context,
	id string,
	title string,
	source string,
) error {
	if title == "" {
		return nil
	}
	current, err := o.deps.Records.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: rename %s: %w", id, err)
	}
	if skipsRename(current, source) {
		return nil
	}
	if _, err := o.deps.Records.Apply(ctx, command.SetTitle{ThreadID: id, Title: title, Source: titleSource(source)}); err != nil {
		return fmt.Errorf("thread: rename %s: %w", id, err)
	}
	return nil
}

func skipsRename(
	current record.Record,
	source string,
) bool {
	switch source {
	case titleSourceDerived:
		return current.Title != ""
	case titleSourceAgent:
		return current.TitleLocked
	}
	return false
}

func titleSource(
	source string,
) string {
	if source == titleSourceDerived || source == titleSourceAgent {
		return source
	}
	return command.UserTitleSource
}

func (o *renaming) RenameByRunner(
	ctx context.Context,
	runnerID string,
	title string,
	source string,
) error {
	runner, ok := o.deps.Runners.ByRunner(runnerID)
	if !ok {
		return fmt.Errorf("thread: rename by runner %s: %w", runnerID, record.ErrNoLiveRunner)
	}
	return o.Rename(ctx, runner.CurrentChatID, title, source)
}
