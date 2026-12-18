package record_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
)

func TestListOrdersByCreationThenID(t *testing.T) {
	r := newRig(t)
	first := r.post(t, ownerOne, lineComment("first"))
	sameMoment := r.post(t, ownerOne, lineComment("same moment"))
	r.host.Clock.Advance(time.Minute)
	later := r.post(t, ownerOne, lineComment("later"))
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, listed, []discussion.Thread{first, sameMoment, later})
}

func TestListWithoutThreadsIsEmptyNotNil(t *testing.T) {
	r := newRig(t)
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, listed, []discussion.Thread{})
}

func TestListNormalisesAThreadStoredWithoutMessages(t *testing.T) {
	r := newRig(t)
	_, err := r.host.Storage.Set("review/o1/bare", []byte(`{"id":"bare","status":"open"}`), nil)
	requireNoError(t, err)
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, listed[0].Messages, []discussion.Message{})
}
