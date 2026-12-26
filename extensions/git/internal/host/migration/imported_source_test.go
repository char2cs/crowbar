package migration_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"
	"unsafe"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	binding "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	domainmigration "github.com/char2cs/crowbar/extensions/git/tests/fake/migration"
)

var _ record.Handoff = migration.Source(nil)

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
	case fault.KindFailed:
		return types.ErrorFailed(failure.Message)
	}
	return types.ErrorFailed(failure.Message)
}

func table(source *domainmigration.Migration) migration.Imports {
	return migration.Imports{Release: handover.Free, Handoff: func() result {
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
		{"none", nil, []record.Entry{}},
		{
			"ordered records",
			[]domainmigration.HandoffEntry{{Name: "locks/a", Data: []byte("1")}, {Name: "review/a", Data: []byte("two")}},
			[]record.Entry{{Key: "locks/a", Value: []byte("1")}, {Key: "review/a", Value: []byte("two")}},
		},
		{"empty value", []domainmigration.HandoffEntry{{Name: "k"}}, []record.Entry{{Key: "k", Value: []byte{}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type handoffCase struct {
	name    string
	entries []domainmigration.HandoffEntry
	want    []record.Entry
}

func (tc handoffCase) check(t *testing.T) {
	source := domainmigration.NewMigration(fault.NewFaults())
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
		{"refused", fault.NewError(fault.KindDeniedRefused, "no"), problem.Refused("no")},
		{"needs approval", fault.NewError(fault.KindDeniedNeedsApproval, "fs"), problem.Error{Kind: problem.KindNeedsApproval, Message: "fs"}},
		{"unavailable", fault.NewError(fault.KindUnavailable, "down"), problem.Error{Kind: problem.KindUnavailable, Message: "down"}},
		{"invalid", fault.NewError(fault.KindInvalid, "bad"), problem.Invalid("bad")},
		{"not found", fault.NewError(fault.KindNotFound, "gone"), problem.Error{Kind: problem.KindNotFound, Message: "gone"}},
		{"conflict", fault.Conflict(7), problem.Error{Kind: problem.KindConflict, Revision: 7}},
		{"timeout", fault.NewError(fault.KindTimeout, ""), problem.Error{Kind: problem.KindTimeout}},
		{"cancelled", fault.NewError(fault.KindCancelled, ""), problem.Error{Kind: problem.KindCancelled}},
		{"full", fault.NewError(fault.KindFull, ""), problem.Error{Kind: problem.KindFull}},
		{"failed", fault.NewError(fault.KindFailed, "boom"), problem.Failed("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type failureCase struct {
	name    string
	failure fault.Error
	want    problem.Error
}

func (tc failureCase) check(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallMigrationHandoff, tc.failure, 1)
	_, err := migration.New(table(domainmigration.NewMigration(faults))).Handoff()
	var got problem.Error
	if !errors.As(err, &got) || got != tc.want {
		t.Fatalf("Handoff() error = %+v, want %+v", got, tc.want)
	}
}

func TestHandoffReleasesEveryHostBufferOnce(t *testing.T) {
	freed := released{}
	records := []cm.Tuple[string, cm.List[uint8]]{{F0: handed("locks"), F1: cm.ToList([]byte("kept"))}}
	source := migration.New(migration.Imports{Release: freed.release, Handoff: func() result {
		return cm.OK[result](cm.ToList(records))
	}})
	got, err := source.Handoff()
	carried := len(got) == 1 && got[0].Key == "locks"
	if err != nil || !carried {
		t.Fatalf("got %+v, %v", got, err)
	}
	freed.requireOnce(t, 3)
}

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want int,
) {
	t.Helper()
	if len(r) != want {
		t.Fatalf("released %d buffers, want %d", len(r), want)
	}
	for _, times := range r {
		if times != 1 {
			t.Fatalf("a buffer was released %d times", times)
		}
	}
}

func handed(text string) string {
	return string([]byte(text))
}
