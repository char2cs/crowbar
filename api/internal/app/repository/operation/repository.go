package operation

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/timer"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
)

type Repository struct {
	Reader     Reader
	Starter    Starter
	Progressor Progressor
	Settler    Settler
	Concluder  Concluder
	Dismisser  Dismisser
	Pending    *query.Pending
	Agent      *command.Agent
	Extension  *command.Extension
	Importer   *command.Importer
	Intents    *intent.Keeper
	Lease      *lease.Keeper
	stop       func()
}

func (r *Repository) Close() {
	r.stop()
}

func New(
	ctx context.Context,
	db *gorm.DB,
	ticker timer.Ticker,
	answers timer.Answers,
	report timer.Reporter,
) (
	*Repository,
	error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: %w", err)
	}
	leases := lease.New(rows, ticker)
	stop, err := lease.Start(ctx, timer.Joined(leases, timer.Answered(answers)), ticker, report)
	if err != nil {
		return nil, err
	}
	operations := command.NewOperations(rows, ticker)
	return &Repository{
		Reader:     operations,
		Starter:    operations,
		Progressor: operations,
		Settler:    operations,
		Concluder:  operations,
		Dismisser:  operations,
		Pending:    query.NewPending(rows),
		Agent:      command.NewAgent(rows, ticker),
		Extension:  command.NewExtension(rows, ticker, leases),
		Importer:   command.NewImporter(rows),
		Intents:    intent.New(rows, ticker),
		Lease:      leases,
		stop:       stop,
	}, nil
}
