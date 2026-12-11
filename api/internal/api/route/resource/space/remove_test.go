package space_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRemoveAnswers(t *testing.T) {
	tests := []struct {
		name       string
		deleteErr  error
		snapshot   error
		leavesNone bool
		operations []domainoperation.Operation
		wantStatus int
		wantBody   string
	}{
		{name: "accepted with the operation", wantStatus: http.StatusAccepted, wantBody: `"operation":{"id":"op-s1","kind":"space.delete"`},
		{name: "refusal comes back", deleteErr: problem.New(problem.Conflict, "work at risk"), wantStatus: http.StatusConflict, wantBody: "work at risk"},
		{name: "unreadable operations fail", snapshot: errors.New("disk"), wantStatus: http.StatusInternalServerError, wantBody: `"success":false`},
		{name: "no delete operation fails", leavesNone: true, wantStatus: http.StatusInternalServerError, wantBody: "left no operation"},
		{
			name:       "newest delete of that space wins",
			leavesNone: true,
			operations: []domainoperation.Operation{
				{ID: "older", Kind: "space.delete", Space: "s1", CreatedAt: time.Unix(10, 0)},
				{ID: "newest", Kind: "space.delete", Space: "s1", CreatedAt: time.Unix(20, 0)},
				{ID: "other-space", Kind: "space.delete", Space: "s2", CreatedAt: time.Unix(30, 0)},
				{ID: "other-kind", Kind: "thread.create", Space: "s1", CreatedAt: time.Unix(40, 0)},
			},
			wantStatus: http.StatusAccepted,
			wantBody:   `"id":"newest"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, seeded("s1")...)
			f.world.deleteErr = tt.deleteErr
			f.world.snapshot = tt.snapshot
			f.world.leavesNone = tt.leavesNone
			f.world.operations = tt.operations

			rec := f.serve(t, http.MethodDelete, "/spaces/s1", "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
