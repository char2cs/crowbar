package record

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type Entry struct {
	ID             extension.ID
	Desired        Desired
	State          State
	Reason         string
	Current        Release
	Previous       *Release
	Staged         *Release
	StorageVersion int
	InstallID      string
	Sequence       int
	Bundled        bool
	WasBundled     bool
}

func New(
	offered Candidate,
) Entry {
	return Entry{
		ID:      offered.ID,
		Desired: DesiredDisabled,
		State:   StateOff,
		Current: offered.Release,
	}
}

func Failed(
	id extension.ID,
	reason string,
) Entry {
	return Entry{
		ID:      id,
		Desired: DesiredDisabled,
		State:   StateQueueFailed,
		Reason:  reason,
	}
}

func (r Entry) clone() Entry {
	r.Previous = copied(r.Previous)
	r.Staged = copied(r.Staged)
	return r
}

func copied(
	release *Release,
) *Release {
	if release == nil {
		return nil
	}
	held := *release
	return &held
}

func (r *Entry) hasRelease() bool {
	return r.Current.Version != ""
}

func (r *Entry) Identify(
	next func() string,
) {
	if r.InstallID != "" || !r.hasRelease() {
		return
	}
	r.InstallID = next()
}

func (r *Entry) Position() Position {
	return Position{ID: r.ID, Sequence: r.Sequence, Released: r.hasRelease(), Bundled: r.Bundled}
}

func (r *Entry) Place(
	held []Entry,
) {
	if r.Sequence != 0 || !r.hasRelease() {
		return
	}
	highest := 0
	for _, other := range held {
		highest = max(highest, other.Sequence)
	}
	r.Sequence = highest + 1
}

func (r *Entry) ComeWithCrowbar() error {
	r.Bundled = true
	r.WasBundled = false
	return nil
}

func (r *Entry) LeaveCrowbar() error {
	if !r.Bundled {
		return nil
	}
	r.Bundled = false
	r.WasBundled = true
	return nil
}

func (r *Entry) Live() bool {
	unfit := r.State == StateNeedsNewerCrowbar || r.State == StateQueueFailed
	return r.Desired == DesiredEnabled && !unfit
}

func (r *Entry) Enable() error {
	if r.Desired == DesiredEnabled {
		return nil
	}
	if err := r.Move(StateIdle); err != nil {
		return err
	}
	r.Desired = DesiredEnabled
	return nil
}

func (r *Entry) Disable() error {
	if r.State == StateOff {
		r.Desired = DesiredDisabled
		return nil
	}
	if err := r.Move(StateOff); err != nil {
		return err
	}
	r.Desired = DesiredDisabled
	return nil
}

func (r *Entry) Move(
	to State,
) error {
	if !r.State.CanMove(to) {
		return fault.Invalid{Reason: "state " + string(r.State) + " does not lead to " + string(to)}
	}
	r.State = to
	r.Reason = ""
	return nil
}

func (r *Entry) Stage(
	offered Candidate,
) error {
	if err := r.requireUpdate(offered); err != nil {
		return err
	}
	staged := offered.Release
	r.Staged = &staged
	return nil
}

func (r *Entry) Upgrade(
	offered Candidate,
) error {
	if err := r.requireUpdate(offered); err != nil {
		return err
	}
	r.swapTo(offered.Release)
	return nil
}

func (r *Entry) Accept() error {
	if r.Staged == nil {
		return fault.Invalid{Reason: "no staged update"}
	}
	r.swapTo(*r.Staged)
	return nil
}

func (r *Entry) Rollback() error {
	if r.Previous == nil {
		return fault.Invalid{Reason: "no previous version"}
	}
	r.Current = *r.Previous
	r.Previous = nil
	r.Staged = nil
	return nil
}

func (r *Entry) Migrated(
	storageVersion int,
) {
	r.StorageVersion = storageVersion
}

func (r *Entry) Settle() {
	r.Previous = nil
}

func (r *Entry) BeginUninstall() error {
	if r.Bundled {
		return Bundled{ID: r.ID}
	}
	if r.Desired == DesiredEnabled {
		return StillOn{ID: r.ID}
	}
	r.Desired = DesiredUninstalling
	return nil
}

func (r *Entry) CheckStorage(
	bundled int,
) {
	if r.StorageVersion > bundled {
		r.State = StateNeedsNewerCrowbar
		r.Reason = NeedsNewerReason
		return
	}
	if r.State != StateNeedsNewerCrowbar {
		return
	}
	r.State = StateOff
	if r.Desired == DesiredEnabled {
		r.State = StateIdle
	}
	r.Reason = ""
}

func (r *Entry) requireUpdate(
	offered Candidate,
) error {
	outcome, err := Decide(r, offered)
	if err != nil {
		return err
	}
	if outcome != OutcomeUpdate {
		return fault.Invalid{Reason: "offered release is not an update"}
	}
	return nil
}

func (r *Entry) swapTo(
	next Release,
) {
	previous := r.Current
	r.Previous = &previous
	r.Current = next
	r.Staged = nil
	r.WasBundled = false
}
