package place_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/place"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
)

func TestNewPlacerListsFoldersThroughItsDeps(t *testing.T) {
	w := newWorld()
	w.threads.known["t1"] = chat.Thread{ID: "t1"}
	w.folders.listErr = errFault
	placer := place.New(w.deps(), pull.New(w.deps()))
	if err := placer.ThreadCreated(space, "t1"); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}
