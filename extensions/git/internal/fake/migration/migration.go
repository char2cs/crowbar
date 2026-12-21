package migration

import (
	"errors"
	"slices"

	"go.bytecodealliance.org/cm"

	binding "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	hostmigration "github.com/char2cs/crowbar/extensions/git/internal/host/migration"
)

type Migration struct {
	faults  *fault.Fake
	entries []HandoffEntry
}

func NewMigration(faults *fault.Fake) *Migration {
	return &Migration{faults: faults}
}

func (m *Migration) Provide(entries ...HandoffEntry) {
	m.entries = append(m.entries, entries...)
}

func (m *Migration) Handoff() (
	entries []HandoffEntry,
	err error,
) {
	if err = m.faults.Trip(fault.CallMigrationHandoff); err != nil {
		return nil, err
	}
	return slices.Clone(m.entries), nil
}

func tmigrationEncodeError(failure fault.Error) types.Error {
	switch failure.Kind {
	case fault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fault.KindTimeout:
		return types.ErrorTimeout()
	case fault.KindCancelled:
		return types.ErrorCancelled()
	case fault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func Table(source *Migration) hostmigration.Imports {
	return hostmigration.Imports{Handoff: func() cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error] {
		entries, err := source.Handoff()
		if err != nil {
			var failure fault.Error
			errors.As(err, &failure)
			return cm.Err[cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error]](tmigrationEncodeError(failure))
		}
		records := make([]cm.Tuple[string, cm.List[uint8]], 0, len(entries))
		for _, entry := range entries {
			records = append(records, cm.Tuple[string, cm.List[uint8]]{F0: entry.Name, F1: cm.ToList(entry.Data)})
		}
		return cm.OK[cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error]](cm.ToList(records))
	}}
}
