package record

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type Record struct {
	ID             domain.ExtensionID
	Desired        Desired
	State          State
	Reason         string
	Current        Release
	Previous       *Release
	Staged         *Release
	StorageVersion int
	InstallID      string
}

func New(
	offered Candidate,
) Record {
	return Record{
		ID:             offered.ID,
		Desired:        DesiredDisabled,
		State:          StateOff,
		Current:        offered.Release,
		StorageVersion: offered.Storage,
	}
}

func Failed(
	id domain.ExtensionID,
	reason string,
) Record {
	return Record{
		ID:      id,
		Desired: DesiredDisabled,
		State:   StateQueueFailed,
		Reason:  reason,
	}
}

func (r *Record) hasRelease() bool {
	return r.Current.Version != ""
}

func (r *Record) Identify(
	next func() string,
) {
	if r.InstallID != "" || !r.hasRelease() {
		return
	}
	r.InstallID = next()
}

func (r *Record) Enable() error {
	if r.Desired == DesiredEnabled {
		return nil
	}
	if err := r.Move(StateIdle); err != nil {
		return err
	}
	r.Desired = DesiredEnabled
	return nil
}

func (r *Record) Disable() error {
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

func (r *Record) Move(
	to State,
) error {
	if !slices.Contains(r.State.allowedNext(), to) {
		return fault.Invalid{Reason: "state " + string(r.State) + " does not lead to " + string(to)}
	}
	r.State = to
	r.Reason = ""
	return nil
}

func (r *Record) Stage(
	offered Candidate,
) error {
	if err := r.requireUpdate(offered); err != nil {
		return err
	}
	staged := offered.Release
	r.Staged = &staged
	return nil
}

func (r *Record) Upgrade(
	offered Candidate,
) error {
	if err := r.requireUpdate(offered); err != nil {
		return err
	}
	r.swapTo(offered.Release)
	return nil
}

func (r *Record) Accept() error {
	if r.Staged == nil {
		return fault.Invalid{Reason: "no staged update"}
	}
	r.swapTo(*r.Staged)
	return nil
}

func (r *Record) Rollback() error {
	if r.Previous == nil {
		return fault.Invalid{Reason: "no previous version"}
	}
	r.Current = *r.Previous
	r.Previous = nil
	r.Staged = nil
	return nil
}

func (r *Record) Migrated(
	storageVersion int,
) {
	r.Previous = nil
	r.StorageVersion = storageVersion
}

func (r *Record) BeginUninstall() error {
	if r.ID == ReservedID {
		return Bundled{ID: r.ID}
	}
	if r.Desired == DesiredEnabled {
		return StillOn{ID: r.ID}
	}
	r.Desired = DesiredUninstalling
	return nil
}

func (r *Record) CheckStorage(
	bundled int,
) {
	if r.StorageVersion > bundled {
		r.State = StateNeedsNewerCrowbar
		r.Reason = needsNewerReason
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

func (r *Record) requireUpdate(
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

func (r *Record) swapTo(
	next Release,
) {
	previous := r.Current
	r.Previous = &previous
	r.Current = next
	r.Staged = nil
}
