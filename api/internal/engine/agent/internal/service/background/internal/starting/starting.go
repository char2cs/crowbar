package starting

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"
)

type Starting struct {
	deps Deps
}

func New(
	deps Deps,
) Starting {
	return Starting{deps: deps}
}

func (s Starting) Start(
	ctx context.Context,
	start background.Start,
) (
	thread.ID,
	error,
) {
	err := s.deps.Keys.Start(ctx, start.Owner, start.Key, func(
		ctx context.Context,
		threadID string,
	) error {
		return s.begin(ctx, threadID, start)
	})
	if err != nil {
		return "", fmt.Errorf("background: start %q of %s: %w", start.Key, start.Owner, err)
	}
	return thread.ID(s.deps.Keys.Thread(start.Owner, start.Key)), nil
}

func (s Starting) begin(
	ctx context.Context,
	threadID string,
	start background.Start,
) error {
	found, err := s.deps.Records.Get(ctx, threadID)
	if errors.Is(err, record.ErrNotFound) {
		found, err = s.create(ctx, threadID, start)
	}
	if err != nil {
		return err
	}
	elsewhere := !startedBy(found, start.Owner) || found.SpaceID != start.SpaceID
	if elsewhere {
		return ErrNotOwned
	}
	return s.deliver(ctx, found, start.Limit)
}

func (s Starting) create(
	ctx context.Context,
	threadID string,
	start background.Start,
) (
	record.Record,
	error,
) {
	provider, err := s.provider(ctx, start.Provider)
	if err != nil {
		return record.Record{}, err
	}
	level, err := s.level(ctx, provider, start.Level)
	if err != nil {
		return record.Record{}, err
	}
	folderID, err := s.deps.Folders.FolderID(ctx, start.Owner, start.SpaceID, start.Folder)
	if err != nil {
		return record.Record{}, fmt.Errorf("row %s: %w", start.Folder, err)
	}
	cwd, err := s.directory(ctx, start, folderID)
	if err != nil {
		return record.Record{}, fmt.Errorf("directory: %w", err)
	}
	return s.deps.Writer.Create(ctx, creator.Spec{
		ID: threadID, SpaceID: start.SpaceID, Folder: folderID, Title: start.Title, Prompt: start.Prompt,
		ProviderID: provider, Model: start.Model, Effort: start.Effort, PermissionLevel: level,
		Surface: model.SurfaceChat, Cwd: cwd, CreatedBy: start.Owner.String(), Background: true, Flow: start.Flow,
	})
}

func (s Starting) provider(
	ctx context.Context,
	asked string,
) (
	string,
	error,
) {
	if asked != "" {
		return asked, nil
	}
	chosen, err := s.deps.Providers.Default(ctx, "")
	if err != nil {
		return "", fmt.Errorf("default agent: %w", err)
	}
	if chosen == "" {
		return "", ErrNoProvider
	}
	return chosen, nil
}

func (s Starting) level(
	ctx context.Context,
	providerID string,
	asked string,
) (
	string,
	error,
) {
	offered, err := s.deps.Providers.List(ctx)
	if err != nil {
		return "", fmt.Errorf("agents: %w", err)
	}
	at := slices.IndexFunc(offered, func(p agent.Provider) bool { return p.ID == providerID })
	if at >= 0 && len(offered[at].PermissionLevels) == 0 {
		return "", nil
	}
	return asked, nil
}

func (s Starting) directory(
	ctx context.Context,
	start background.Start,
	folderID string,
) (
	string,
	error,
) {
	if start.Cwd != "" {
		return start.Cwd, nil
	}
	path, err := s.folderPath(ctx, folderID)
	if err != nil || path != "" {
		return path, err
	}
	return s.deps.Roots.Root(ctx, start.SpaceID)
}

func (s Starting) folderPath(
	ctx context.Context,
	folderID string,
) (
	string,
	error,
) {
	if folderID == "" {
		return "", nil
	}
	return s.deps.Paths.Path(ctx, folderID)
}

func (s Starting) deliver(
	ctx context.Context,
	found record.Record,
	limit time.Duration,
) error {
	undelivered, err := s.undelivered(ctx, found)
	if err != nil || !undelivered {
		return err
	}
	return s.sending(ctx, found.ID, limit, func() error {
		return s.delivered(ctx, found.ID, s.send(ctx, found))
	})
}

func (s Starting) sending(
	ctx context.Context,
	threadID string,
	limit time.Duration,
	send func() error,
) error {
	s.deps.Sending.Begin(threadID)
	defer s.deps.Look(ctx, threadID)
	defer s.deps.Sending.End(threadID)
	s.deps.Look(ctx, threadID)
	if err := s.deps.Arm(ctx, threadID, limit); err != nil {
		return err
	}
	return send()
}

func (s Starting) undelivered(
	ctx context.Context,
	found record.Record,
) (
	bool,
	error,
) {
	state := record.StateOf(found)
	if state == record.StatePending {
		return true, nil
	}
	if state != record.StateReady || found.Prompt == "" {
		return false, nil
	}
	st, err := s.deps.Ledger.State(ctx, found.ID)
	if err != nil {
		return false, fmt.Errorf("ledger: %w", err)
	}
	return neverArrived(st), nil
}

func neverArrived(
	st ledger.State,
) bool {
	if _, ran := st.LastTurn(); ran {
		return false
	}
	sent, ok := st.LastPrompt()
	return !ok || lost(sent)
}

func (s Starting) send(
	ctx context.Context,
	found record.Record,
) error {
	if record.StateOf(found) == record.StatePending {
		if _, err := s.deps.Records.Apply(ctx, starter.Ready{ThreadID: found.ID}); err != nil {
			return err
		}
	}
	st, err := s.deps.Ledger.State(ctx, found.ID)
	if err != nil {
		return fmt.Errorf("ledger: %w", err)
	}
	request, _ := attempt(st, firstRequest(found.ID))
	sent := submission.WithSender(ctx, background.AuthorExtension)
	_, err = s.deps.Runs.Send(sent, found.ID, found.Prompt, request, "", nil)
	return err
}

func (s Starting) delivered(
	ctx context.Context,
	threadID string,
	failure error,
) error {
	if failure == nil || ctx.Err() != nil {
		return failure
	}
	found, err := s.deps.Records.Get(ctx, threadID)
	if err != nil {
		return errors.Join(failure, err)
	}
	if record.StateOf(found) == record.StateFailed {
		return nil
	}
	_, err = s.deps.Failer.Fail(ctx, threadID, problem.Of(failure).Message)
	return err
}
