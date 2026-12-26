package world

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Sessions struct {
	Space interface {
		PutSpace(
			ctx context.Context,
			s space.Space,
		) error
		PutFolder(
			ctx context.Context,
			f folder.Folder,
		) error
		Close() error
	}
	Folder interface {
		PutFolder(
			ctx context.Context,
			write intake.Write,
		) error
		MintThread(
			ctx context.Context,
			thread intake.Minted,
		) error
		Close() error
	}
	Pending interface {
		PutFolder(
			ctx context.Context,
			write intake.Write,
		) error
		MintThread(
			ctx context.Context,
			thread intake.Minted,
		) error
		PutOperation(
			ctx context.Context,
			op operation.Operation,
		) error
		Close() error
	}
	Thread interface {
		PutThread(
			ctx context.Context,
			write intake.ThreadWrite,
		) error
		Close() error
	}
	Drop interface {
		PutOperation(
			ctx context.Context,
			op operation.Operation,
		) error
		DropLegacy(ctx context.Context) error
		Close() error
	}
	Terminals interface {
		PutSession(
			ctx context.Context,
			record terminal.Record,
		) error
		Close() error
	}
	Handoff interface {
		Put(
			ctx context.Context,
			key string,
			value []byte,
		) error
	}
	Moves interface {
		Move(
			ctx context.Context,
			thread thread.ID,
			folder string,
		) error
	}
	Clock interface {
		Now() time.Time
	}
}

func (w World) Impls(
	s Sessions,
) (
	impls apply.Routines,
) {
	return migration.ImplsOver(migration.ImplArgs{
		Spaces:    newOpener(s.Space),
		Folders:   newOpener(s.Folder),
		Threads:   newOpener(s.Thread),
		Pending:   newOpener(s.Pending),
		Drop:      newOpener(s.Drop),
		Terminals: newOpener(s.Terminals),
		Handoff:   s.Handoff,
		Moves:     s.Moves,
		Clock:     s.Clock,
	}, migration.LegacySources{
		Snapshots:  w,
		Chats:      w,
		Ledger:     w.ledger,
		Operations: w,
	})
}

func (w World) ledger(
	home.Home,
) handoffrecord.Ledger {
	return w
}
