package migration_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	binding "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakemigration "github.com/char2cs/crowbar/extensions/git/internal/fake/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
	"go.bytecodealliance.org/cm"
)

var _ migrate.Handoff = (*migration.Source)(nil)

type result = cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error]

func encodeError(failure fault.Error) types.Error {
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

func table(source *fakemigration.Migration) migration.Imports {
	return migration.Imports{Handoff: func() result {
		entries, err := source.Handoff()
		if err != nil {
			var failure fault.Error
			errors.As(err, &failure)
			return cm.Err[result](encodeError(failure))
		}
		records := make([]cm.Tuple[string, cm.List[uint8]], 0, len(entries))
		for _, entry := range entries {
			records = append(records, cm.Tuple[string, cm.List[uint8]]{F0: entry.Name, F1: cm.ToList(entry.Data)})
		}
		return cm.OK[result](cm.ToList(records))
	}}
}

func TestHandoffCarriesTheRecordsTheUpgradeKept(t *testing.T) {
	cases := []handoffCase{
		{"none", nil, []migrate.Entry{}},
		{
			"ordered records",
			[]fakemigration.HandoffEntry{{Name: "locks/a", Data: []byte("1")}, {Name: "review/a", Data: []byte("two")}},
			[]migrate.Entry{{Key: "locks/a", Value: []byte("1")}, {Key: "review/a", Value: []byte("two")}},
		},
		{"empty value", []fakemigration.HandoffEntry{{Name: "k"}}, []migrate.Entry{{Key: "k", Value: []byte{}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type handoffCase struct {
	name    string
	entries []fakemigration.HandoffEntry
	want    []migrate.Entry
}

func (tc handoffCase) check(t *testing.T) {
	source := fakemigration.NewMigration(fault.NewFaults())
	source.Provide(tc.entries...)
	got, err := migration.New(table(source)).Handoff()
	if err != nil {
		t.Fatalf("Handoff() error = %v", err)
	}
	if !sameEntries(got, tc.want) {
		t.Fatalf("Handoff() = %v, want %v", got, tc.want)
	}
}

func sameEntries(
	got []migrate.Entry,
	want []migrate.Entry,
) bool {
	return slices.EqualFunc(got, want, func(
		a migrate.Entry,
		b migrate.Entry,
	) bool {
		return a.Key == b.Key && bytes.Equal(a.Value, b.Value)
	})
}

func TestHandoffReportsTheHostFailureWithItsKind(t *testing.T) {
	cases := []failureCase{
		{"refused", fault.NewError(fault.KindDeniedRefused, "no"), guest.Refused("no")},
		{"needs approval", fault.NewError(fault.KindDeniedNeedsApproval, "fs"), guest.NeedsApproval("fs")},
		{"unavailable", fault.NewError(fault.KindUnavailable, "down"), guest.Error{Kind: guest.KindUnavailable, Message: "down"}},
		{"invalid", fault.NewError(fault.KindInvalid, "bad"), guest.Invalid("bad")},
		{"not found", fault.NewError(fault.KindNotFound, "gone"), guest.Error{Kind: guest.KindNotFound, Message: "gone"}},
		{"conflict", fault.Conflict(7), guest.Error{Kind: guest.KindConflict, Revision: 7}},
		{"timeout", fault.NewError(fault.KindTimeout, ""), guest.Error{Kind: guest.KindTimeout}},
		{"cancelled", fault.NewError(fault.KindCancelled, ""), guest.Error{Kind: guest.KindCancelled}},
		{"full", fault.NewError(fault.KindFull, ""), guest.Error{Kind: guest.KindFull}},
		{"failed", fault.NewError(fault.KindFailed, "boom"), guest.Failed("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type failureCase struct {
	name    string
	failure fault.Error
	want    guest.Error
}

func (tc failureCase) check(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallMigrationHandoff, tc.failure, 1)
	_, err := migration.New(table(fakemigration.NewMigration(faults))).Handoff()
	var got guest.Error
	if !errors.As(err, &got) || got != tc.want {
		t.Fatalf("Handoff() error = %+v, want %+v", got, tc.want)
	}
}
