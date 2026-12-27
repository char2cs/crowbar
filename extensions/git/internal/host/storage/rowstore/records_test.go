package rowstore_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/rowstore"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakestorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
)

func TestARecordIsKeptPerFolder(t *testing.T) {
	kept := rowstore.NewRecords(fakestorage.Table(fakestorage.NewStorage(fault.NewFaults())))
	want := pr.Record{Branch: "feat", Status: pr.PullOpen}
	if _, found, err := kept.Load("a"); found || err != nil {
		t.Fatalf("before = %v, %v", found, err)
	}
	if err := kept.Save("a", want); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, found, err := kept.Load("a")
	if !found || err != nil {
		t.Fatalf("a = %v, %v", found, err)
	}
	if got != want {
		t.Fatalf("a = %+v, want %+v", got, want)
	}
	if _, found, err := kept.Load("b"); found || err != nil {
		t.Fatalf("b = %v, %v", found, err)
	}
}

func TestRecordsReportACorruptValueAndAFaultyStore(t *testing.T) {
	faults := fault.NewFaults()
	backing := fakestorage.NewStorage(faults)
	kept := rowstore.NewRecords(fakestorage.Table(backing))
	if _, err := backing.Set("pulls/a", []byte("{"), nil); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, _, err := kept.Load("a"); err == nil {
		t.Fatal("a corrupt record was read")
	}
	faults.Inject(fault.CallStorageSet, fault.NewError(fault.KindFull, "quota"), 1)
	if err := kept.Save("a", pr.Record{}); problem.AsError(err).Kind != problem.KindFull {
		t.Fatalf("save = %v", err)
	}
}
