package structure_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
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
	err := structure.NewDelete(&deleteFolders{}, threads).Thread(context.Background(), "t1")
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v, want %v", err, failure)
	}
	if !slices.Equal(threads.deleted, []string{"t1"}) {
		t.Fatalf("deleted = %v", threads.deleted)
	}
}
