package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestCreateRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	create := func(req newthread.CreateRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Creation.Create(t.Context(), req)
			return err
		}
	}
	runErrCases(t, []errCase{
		{name: "no space", run: create(newthread.CreateRequest{ID: validID}), fail: thread.ErrSpaceRequired},
		{name: "id not a uuid", run: create(newthread.CreateRequest{ID: "x", Space: "s"}), fail: thread.ErrIDInvalid},
		{name: "empty id", run: create(newthread.CreateRequest{Space: "s"}), fail: thread.ErrIDInvalid},
		{
			name: "unknown surface",
			run:  create(newthread.CreateRequest{ID: validID, Space: "s", Surface: "tty"}),
			fail: thread.ErrUnknownSurface,
		},
	})
}
