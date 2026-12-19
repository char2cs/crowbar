package script

import (
	"testing"

	domainnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
)

func TestRecordedNoticesStoresNoticesPerThread(t *testing.T) {
	notices := Notices{ByThread: map[string]domainnotice.Notice{}}
	if err := notices.Set("t", domainnotice.Notice{Text: "hi"}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got, found, err := notices.Get("t")
	if err != nil || !found {
		t.Fatalf("Get = %+v, %v, %v", got, found, err)
	}
	if got.Text != "hi" {
		t.Fatalf("got %v, want %v", got.Text, "hi")
	}
	if _, found, _ = notices.Get("other"); found {
		t.Fatal("found a notice for another thread")
	}
}
