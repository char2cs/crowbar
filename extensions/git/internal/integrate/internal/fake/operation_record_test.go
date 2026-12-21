package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
)

type finisher interface {
	Succeed(note string) error
	Fail(reason string) error
}

type recordCase struct {
	name          string
	act           func(o finisher)
	wantSucceeded bool
	wantFailed    bool
	wantNote      string
}

func (tc recordCase) run(t *testing.T) {
	w := fake.NewWorld()
	if _, err := w.Start("integrate", "Integrating", "f1"); err != nil {
		t.Fatal(err)
	}
	record := w.Operation()
	tc.act(record)
	failed := record.Succeeded() != tc.wantSucceeded || record.Failed() != tc.wantFailed || record.Note() != tc.wantNote
	if failed {
		t.Fatalf("record = %+v", record)
	}
	if record.Folder() != "f1" {
		t.Fatalf("folder = %q", record.Folder())
	}
}

func TestOperationRecordTracksItsOutcome(t *testing.T) {
	cases := []recordCase{
		{name: "pending", act: func(finisher) {}},
		{name: "succeeded", act: func(o finisher) { _ = o.Succeed("done") }, wantSucceeded: true, wantNote: "done"},
		{name: "failed", act: func(o finisher) { _ = o.Fail("bad") }, wantFailed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
