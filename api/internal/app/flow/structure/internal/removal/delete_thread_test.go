package removal_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	threadstructure "github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
)

func TestDeleteThread(t *testing.T) {
	tests := []struct {
		name    string
		cascade []string
		failure error
	}{
		{name: "deletes through the agent"},
		{name: "returns the thread and its descendants", cascade: []string{"t2", "t3"}},
		{name: "the agent's refusal is returned", failure: removal.ErrSubtreeWorking},
		{name: "other failures are wrapped", failure: errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runDeleteThread(t, tt.cascade, tt.failure) })
	}
}

func runDeleteThread(
	t *testing.T,
	cascade []string,
	failure error,
) {
	t.Helper()
	threads := &deleteThreads{deleteErr: failure, cascade: map[string][]string{"t1": cascade}}
	got, err := removal.New(&deleteFolders{}, threads, threads, &deleteRecord{}, &deleteRecord{}).Thread(context.Background(), request.Delete{ID: "t1"})
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v, want %v", err, failure)
	}
	wantIDs := append([]string{"t1"}, cascade...)
	if failure != nil {
		wantIDs = nil
	}
	if !slices.Equal(got, wantIDs) {
		t.Fatalf("ids = %v, want %v", got, wantIDs)
	}
	if !slices.Equal(threads.deleted, []string{"t1"}) {
		t.Fatalf("deleted = %v", threads.deleted)
	}
}

var _ threadstructure.Deleter = removal.Deleter(nil)
