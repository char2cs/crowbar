package migration_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"go.bytecodealliance.org/cm"

	binding "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
)

var _ record.Handoff = (*migration.Source)(nil)

type result = cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error]

func encodeError(failure fake.Error) types.Error {
	switch failure.Kind {
	case fake.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fake.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fake.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fake.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fake.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fake.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fake.KindTimeout:
		return types.ErrorTimeout()
	case fake.KindCancelled:
		return types.ErrorCancelled()
	case fake.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func table(source *fake.Migration) migration.Imports {
	return migration.Imports{Handoff: func() result {
		entries, err := source.Handoff()
		if err != nil {
			var failure fake.Error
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
		{"none", nil, []record.Entry{}},
		{
			"ordered records",
			[]fake.HandoffEntry{{Name: "locks/a", Data: []byte("1")}, {Name: "review/a", Data: []byte("two")}},
			[]record.Entry{{Key: "locks/a", Value: []byte("1")}, {Key: "review/a", Value: []byte("two")}},
		},
		{"empty value", []fake.HandoffEntry{{Name: "k"}}, []record.Entry{{Key: "k", Value: []byte{}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type handoffCase struct {
	name    string
	entries []fake.HandoffEntry
	want    []record.Entry
}

func (tc handoffCase) check(t *testing.T) {
	source := fake.NewMigration(fake.NewFaults())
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
	got []record.Entry,
	want []record.Entry,
) bool {
	return slices.EqualFunc(got, want, func(
		a record.Entry,
		b record.Entry,
	) bool {
		return a.Key == b.Key && bytes.Equal(a.Value, b.Value)
	})
}

func TestHandoffReportsTheHostFailureWithItsKind(t *testing.T) {
	cases := []failureCase{
		{"refused", fake.NewError(fake.KindDeniedRefused, "no"), problem.Refused("no")},
		{"needs approval", fake.NewError(fake.KindDeniedNeedsApproval, "fs"), problem.NeedsApproval("fs")},
		{"unavailable", fake.NewError(fake.KindUnavailable, "down"), problem.Error{Kind: problem.KindUnavailable, Message: "down"}},
		{"invalid", fake.NewError(fake.KindInvalid, "bad"), problem.Invalid("bad")},
		{"not found", fake.NewError(fake.KindNotFound, "gone"), problem.Error{Kind: problem.KindNotFound, Message: "gone"}},
		{"conflict", fake.Conflict(7), problem.Error{Kind: problem.KindConflict, Revision: 7}},
		{"timeout", fake.NewError(fake.KindTimeout, ""), problem.Error{Kind: problem.KindTimeout}},
		{"cancelled", fake.NewError(fake.KindCancelled, ""), problem.Error{Kind: problem.KindCancelled}},
		{"full", fake.NewError(fake.KindFull, ""), problem.Error{Kind: problem.KindFull}},
		{"failed", fake.NewError(fake.KindFailed, "boom"), problem.Failed("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type failureCase struct {
	name    string
	failure fake.Error
	want    problem.Error
}

func (tc failureCase) check(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallMigrationHandoff, tc.failure, 1)
	_, err := migration.New(table(fake.NewMigration(faults))).Handoff()
	var got problem.Error
	if !errors.As(err, &got) || got != tc.want {
		t.Fatalf("Handoff() error = %+v, want %+v", got, tc.want)
	}
}
