package record

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

const factSource = "extension.registry"

type entryRepository struct {
	reads   store.Keyed[Entry, domainextension.ID]
	writes  store.Atomic[Entry, domainextension.ID]
	emitter signal.Emitter
	ids     func() string
}

func newRepository(
	reads store.Keyed[Entry, domainextension.ID],
	writes store.Atomic[Entry, domainextension.ID],
	emitter signal.Emitter,
	ids func() string,
) *entryRepository {
	return &entryRepository{reads: reads, writes: writes, emitter: emitter, ids: ids}
}

func (r *entryRepository) Find(
	ctx context.Context,
	id domainextension.ID,
) (
	found *Entry,
	err error,
) {
	found, err = r.reads.FindByKey(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("record: find %s: %w", id, err)
	}
	return found, nil
}

func (r *entryRepository) Decide(
	ctx context.Context,
	offered Candidate,
) (
	outcome Outcome,
	err error,
) {
	installed, err := r.Find(ctx, offered.ID)
	if err != nil {
		return "", err
	}
	return Decide(installed, offered)
}

func (r *entryRepository) Put(
	ctx context.Context,
	next Entry,
) error {
	return r.atomically(ctx, next.ID, func(
		tx store.Tx[Entry, domainextension.ID],
	) error {
		return r.write(ctx, tx, next)
	})
}

func (r *entryRepository) Change(
	ctx context.Context,
	id domainextension.ID,
	mutate func(*Entry) error,
) error {
	return r.ChangeWith(ctx, id, mutate, alone)
}

func alone(
	any,
) error {
	return nil
}

func (r *entryRepository) ChangeWith(
	ctx context.Context,
	id domainextension.ID,
	mutate func(*Entry) error,
	alongside func(native any) error,
) error {
	return r.atomically(ctx, id, func(
		tx store.Tx[Entry, domainextension.ID],
	) error {
		found, err := tx.FindByKey(ctx, id)
		if err != nil {
			return err
		}
		if found == nil {
			return fault.NotFound{What: "extension " + id.String()}
		}
		before := found.clone()
		if err := mutate(found); err != nil {
			return err
		}
		if err := alongside(tx.Native()); err != nil {
			return err
		}
		if reflect.DeepEqual(before, *found) {
			return nil
		}
		return r.write(ctx, tx, *found)
	})
}

func (r *entryRepository) Migrate(
	ctx context.Context,
	id domainextension.ID,
	storageVersion int,
	write func(native any) error,
) error {
	return r.atomically(ctx, id, func(
		tx store.Tx[Entry, domainextension.ID],
	) error {
		found, err := tx.FindByKey(ctx, id)
		if err != nil {
			return err
		}
		if found == nil {
			return fault.NotFound{What: "extension " + id.String()}
		}
		if err = write(tx.Native()); err != nil {
			return err
		}
		found.Migrated(storageVersion)
		return r.write(ctx, tx, *found)
	})
}

func (r *entryRepository) Remove(
	ctx context.Context,
	id domainextension.ID,
) error {
	return r.atomically(ctx, id, func(
		tx store.Tx[Entry, domainextension.ID],
	) error {
		found, err := tx.FindByKey(ctx, id)
		if err != nil {
			return err
		}
		if err = beginUninstall(found); err != nil {
			return err
		}
		if err = tx.Delete(ctx, id); err != nil {
			return err
		}
		return r.announce(ctx, tx, id, StateOff, "")
	})
}

func beginUninstall(
	found *Entry,
) error {
	if found == nil {
		return nil
	}
	return found.BeginUninstall()
}

func (r *entryRepository) atomically(
	ctx context.Context,
	id domainextension.ID,
	fn func(tx store.Tx[Entry, domainextension.ID]) error,
) error {
	if err := r.writes.Atomically(ctx, fn); err != nil {
		return fmt.Errorf("record: write %s: %w", id, err)
	}
	return nil
}

func (r *entryRepository) write(
	ctx context.Context,
	tx store.Tx[Entry, domainextension.ID],
	next Entry,
) error {
	next.Identify(r.ids)
	held, err := tx.FindAll(ctx)
	if err != nil {
		return err
	}
	next.Place(held)
	if err := tx.Save(ctx, next); err != nil {
		return err
	}
	return r.announce(ctx, tx, next.ID, next.State, next.Current.Version)
}

func (r *entryRepository) announce(
	ctx context.Context,
	tx store.Tx[Entry, domainextension.ID],
	id domainextension.ID,
	state State,
	version Version,
) error {
	payload, err := json.Marshal(changePayload{ID: id.String(), State: state, Version: version})
	if err != nil {
		return err
	}
	return r.emitter.Emit(ctx, tx.Native(), event.Fact{
		Name:    event.ExtensionChanged,
		Target:  id.String(),
		Payload: payload,
		Source:  factSource,
	})
}

func (r *entryRepository) IdentifyAll(
	ctx context.Context,
) error {
	err := r.writes.Atomically(ctx, func(
		tx store.Tx[Entry, domainextension.ID],
	) error {
		return r.identifyEach(ctx, tx)
	})
	if err != nil {
		return fmt.Errorf("record: identify: %w", err)
	}
	return nil
}

func (r *entryRepository) identifyEach(
	ctx context.Context,
	tx store.Tx[Entry, domainextension.ID],
) error {
	all, err := tx.FindAll(ctx)
	if err != nil {
		return err
	}
	slices.SortFunc(all, byID)
	for _, held := range all {
		if err = r.identify(ctx, tx, held); err != nil {
			return err
		}
	}
	return nil
}

func byID(
	a Entry,
	b Entry,
) int {
	return cmp.Compare(a.ID, b.ID)
}

func (r *entryRepository) identify(
	ctx context.Context,
	tx store.Tx[Entry, domainextension.ID],
	held Entry,
) error {
	complete := held.InstallID != "" && held.Sequence != 0
	if complete || !held.hasRelease() {
		return nil
	}
	return r.write(ctx, tx, held)
}

func (r *entryRepository) List(
	ctx context.Context,
) (
	listed []*Entry,
	err error,
) {
	err = r.writes.Atomically(ctx, func(
		tx store.Tx[Entry, domainextension.ID],
	) error {
		all, findErr := tx.FindAll(ctx)
		if findErr != nil {
			return findErr
		}
		for index := range all {
			listed = append(listed, &all[index])
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("record: list: %w", err)
	}
	slices.SortFunc(listed, byPosition)
	return listed, nil
}

func byPosition(
	a *Entry,
	b *Entry,
) int {
	return a.Position().Compare(b.Position())
}

func (r *entryRepository) Fail(
	ctx context.Context,
	id domainextension.ID,
	reason string,
) error {
	return r.atomically(ctx, id, func(
		tx store.Tx[Entry, domainextension.ID],
	) error {
		found, err := tx.FindByKey(ctx, id)
		if err != nil {
			return err
		}
		if found != nil && found.hasRelease() {
			return nil
		}
		return r.write(ctx, tx, Failed(id, reason))
	})
}

func Decide(
	installed *Entry,
	offered Candidate,
) (
	outcome Outcome,
	err error,
) {
	if installed != nil && installed.Bundled {
		return "", Reserved{ID: offered.ID}
	}
	if offered.Compat == CompatNeedsNewer {
		return "", NeedsNewer{ID: offered.ID}
	}
	if installed == nil || !installed.hasRelease() {
		return OutcomeInstall, nil
	}
	return decideAgainst(installed.Current, offered.Release)
}

func decideAgainst(
	current Release,
	offered Release,
) (
	outcome Outcome,
	err error,
) {
	switch current.Version.Compare(offered.Version) {
	case 0:
		return decideSameVersion(current, offered)
	case 1:
		return "", Downgrade{Installed: current.Version, Offered: offered.Version}
	default:
		return OutcomeUpdate, nil
	}
}

func decideSameVersion(
	current Release,
	offered Release,
) (
	outcome Outcome,
	err error,
) {
	if current.Digest == offered.Digest {
		return OutcomeAlreadyInstalled, nil
	}
	return "", DigestMismatch{Version: current.Version}
}

func NewRepository(
	reads store.Keyed[Entry, domainextension.ID],
	writes store.Atomic[Entry, domainextension.ID],
	emitter signal.Emitter,
	ids func() string,
) Repository {
	held := newRepository(reads, writes, emitter, ids)
	return held
}
