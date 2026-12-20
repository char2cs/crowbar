package fake_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
)

type startCase struct {
	name        string
	faults      []string
	wantStarted int
	wantErr     bool
}

func (tc startCase) run(t *testing.T) {
	w := fake.NewWorld()
	for _, name := range tc.faults {
		fake.Fault(name)(w)
	}
	operation, err := w.Start("integrate", "Integrating", "folder-1")
	if (err != nil) != tc.wantErr || w.Started() != tc.wantStarted {
		t.Fatalf("err = %v, started = %d", err, w.Started())
	}
	failed := !tc.wantErr && (operation == nil || w.Operation().Kind() != "integrate")
	if failed {
		t.Fatalf("operation = %+v", w.Operation())
	}
}

func TestStartRecordsTheOperationUnlessFaulted(t *testing.T) {
	cases := []startCase{
		{name: "recorded", wantStarted: 1},
		{name: "faulted", faults: []string{"start"}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFailReplacesAFaultWithTheGivenError(t *testing.T) {
	w := fake.NewWorld()
	custom := errors.New("custom")
	w.Fail("start", custom)
	_, err := w.Start("integrate", "Integrating", "folder-1")
	if !errors.Is(err, custom) {
		t.Fatalf("err = %v", err)
	}
}
