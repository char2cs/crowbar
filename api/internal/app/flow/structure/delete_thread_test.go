package structure_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestDeleteThread(t *testing.T) {
	tests := []struct {
		name    string
		failure error
	}{
		{name: "deletes through the agent"},
		{name: "the agent's refusal is returned", failure: structure.ErrSubtreeWorking},
		{name: "other failures are wrapped", failure: errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runDeleteThread(t, tt.failure) })
	}
}

func runDeleteThread(
	t *testing.T,
	failure error,
) {
	t.Helper()
	threads := &deleteThreads{deleteErr: failure}
	got, err := structure.NewDelete(&deleteFolders{}, threads).Thread(context.Background(), "t1")
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v, want %v", err, failure)
	}
	wantIDs := []string{"t1"}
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

var _ usecase.Deleter = (*structure.Delete)(nil)
