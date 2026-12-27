package rowstore_test

import (
	"maps"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/rowstore"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakestorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
)

func TestMarksAreKeptPerRepository(t *testing.T) {
	kept := rowstore.NewMarks(fakestorage.Table(fakestorage.NewStorage(fault.NewFaults())))
	want := map[string]string{"repo:/a/wt:/w": "1x", "repo:/a/branch:dev": "2y"}
	if got, err := kept.Load("repo:/a"); len(got) != 0 || err != nil {
		t.Fatalf("before = %v, %v", got, err)
	}
	if err := kept.Save("repo:/a", want); err != nil {
		t.Fatalf("save: %v", err)
	}
	if got, err := kept.Load("repo:/a"); !maps.Equal(got, want) || err != nil {
		t.Fatalf("a = %v, %v", got, err)
	}
	if got, err := kept.Load("repo:/b"); len(got) != 0 || err != nil {
		t.Fatalf("b = %v, %v", got, err)
	}
}

func TestMarksReportACorruptValueAndAFaultyStore(t *testing.T) {
	faults := fault.NewFaults()
	backing := fakestorage.NewStorage(faults)
	kept := rowstore.NewMarks(fakestorage.Table(backing))
	if _, err := backing.Set("seen/repo:/a", []byte("{"), nil); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := kept.Load("repo:/a"); err == nil {
		t.Fatal("corrupt marks were read")
	}
	faults.Inject(fault.CallStorageSet, fault.NewError(fault.KindFull, "quota"), 1)
	if err := kept.Save("repo:/a", nil); problem.AsError(err).Kind != problem.KindFull {
		t.Fatalf("save = %v", err)
	}
}
