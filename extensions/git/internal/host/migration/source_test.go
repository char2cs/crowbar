package migration_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	binding "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
	"go.bytecodealliance.org/cm"
)

var _ migrate.Handoff = (*migration.Source)(nil)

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
		{"none", nil, []migrate.Entry{}},
		{
			"ordered records",
			[]fake.HandoffEntry{{Name: "locks/a", Data: []byte("1")}, {Name: "review/a", Data: []byte("two")}},
			[]migrate.Entry{{Key: "locks/a", Value: []byte("1")}, {Key: "review/a", Value: []byte("two")}},
		},
		{"empty value", []fake.HandoffEntry{{Name: "k"}}, []migrate.Entry{{Key: "k", Value: []byte{}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type handoffCase struct {
	name    string
	entries []fake.HandoffEntry
	want    []migrate.Entry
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
