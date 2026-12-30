package reading

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Reading struct {
	deps Deps
}

func New(
	deps Deps,
) Reading {
	return Reading{deps: deps}
}

func (r Reading) Status(
	ctx context.Context,
	id thread.ID,
) (
	background.ChatStatus,
	error,
) {
	found, err := r.deps.Records.Get(ctx, id.String())
	if err != nil {
		return background.ChatStatus{}, fmt.Errorf("background: status of %s: %w", id, err)
	}
	verdict, err := r.deps.Judge.Of(ctx, id.String())
	if err != nil {
		return background.ChatStatus{}, fmt.Errorf("background: status of %s: %w", id, err)
	}
	st, err := r.deps.Ledger.State(ctx, id.String())
	if err != nil {
		return background.ChatStatus{}, fmt.Errorf("background: status of %s: %w", id, err)
	}
	turns, err := r.deps.Turns.Turns(ctx, id.String())
	if err != nil {
		return background.ChatStatus{}, fmt.Errorf("background: status of %s: %w", id, err)
	}
	level, err := r.level(ctx, found)
	if err != nil {
		return background.ChatStatus{}, fmt.Errorf("background: status of %s: %w", id, err)
	}
	return background.ChatStatus{
		Thread: id, Title: found.Title, State: verdict.State, End: verdict.End, Reason: verdict.Reason,
		Asks: verdict.Asks, ResetsAt: verdict.ResetsAt, Text: st.Summary().Reply, Level: level, Cwd: found.Cwd,
		PersonWrote: slices.ContainsFunc(turns, byPerson),
	}, nil
}

func byPerson(
	turn chat.LedgerTurn,
) bool {
	return turn.Author == background.AuthorPerson
}

func (r Reading) level(
	ctx context.Context,
	found record.Record,
) (
	string,
	error,
) {
	offered, err := r.deps.Providers.List(ctx)
	if err != nil {
		return "", err
	}
	levelled := slices.ContainsFunc(offered, func(p agent.Provider) bool {
		return p.ID == found.ProviderID && len(p.PermissionLevels) > 0
	})
	if !levelled {
		return "", nil
	}
	return found.PermissionLevel, nil
}

func (r Reading) Messages(
	ctx context.Context,
	id thread.ID,
	last int,
) (
	messages []background.Message,
	err error,
) {
	turns, err := r.deps.Turns.Turns(ctx, id.String())
	if err != nil {
		return nil, fmt.Errorf("background: messages of %s: %w", id, err)
	}
	for _, turn := range turns {
		if turn.Author != "" {
			messages = append(messages, background.Message{Author: turn.Author, Text: turn.Text, At: turn.At})
		}
	}
	return messages[max(len(messages)-last, 0):], nil
}

func (r Reading) Providers(
	ctx context.Context,
) (
	[]agent.Provider,
	error,
) {
	return r.deps.Providers.List(ctx)
}

func (r Reading) Directory(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	found, err := r.deps.Records.Get(ctx, threadID)
	if errors.Is(err, record.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("background: directory of %s: %w", threadID, err)
	}
	if found.CreatedBy == "" {
		return "", nil
	}
	return found.Cwd, nil
}
