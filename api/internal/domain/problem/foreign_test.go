package problem_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"testing"

	asynxmodels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"

	engineterminal "github.com/char2cs/crowbar/api/internal/core/terminal"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
	"github.com/char2cs/crowbar/api/internal/engine/fs/safepath"
	enginegit "github.com/char2cs/crowbar/api/internal/engine/git"
	enginesearch "github.com/char2cs/crowbar/api/internal/engine/search"
)

func TestCodeOf_ForeignErrors(t *testing.T) {
	cases := []struct {
		err  error
		want problem.Code
	}{
		{fs.ErrNotExist, problem.NotFound},
		{fs.ErrExist, problem.Conflict},
		{fs.ErrInvalid, problem.InvalidArgument},
		{fs.ErrPermission, problem.Forbidden},
		{asynxmodels.ErrNotFound, problem.NotFound},
		{asynxmodels.ErrValidation, problem.Unprocessable},
		{asynxmodels.ErrPipelineFailed, problem.Conflict},
		{asynxmodels.ErrQueueFull, problem.Unavailable},
		{asynxmodels.ErrShuttingDown, problem.Unavailable},
		{asynxmodels.ErrDeliveryParked, problem.Unavailable},
		{asynxmodels.ErrForgetInProgress, problem.Conflict},
		{context.DeadlineExceeded, problem.Timeout},
	}
	for _, tc := range cases {
		t.Run(tc.err.Error(), func(t *testing.T) {
			assert.Equal(t, tc.want, problem.CodeOf(fmt.Errorf("op: %w", tc.err)))
		})
	}
}

func TestCodeOf_AnOSPathErrorIsNotFound(t *testing.T) {
	_, err := os.Lstat(t.TempDir() + "/ghost")

	assert.Equal(t, problem.NotFound, problem.CodeOf(fmt.Errorf("mutate: copy: %w", err)))
}

func TestCodeOf_EverySentinelKeepsItsStatus(t *testing.T) {
	cases := []struct {
		err    error
		status int
	}{
		{problem.ErrNotFound, http.StatusNotFound},
		{engineterminal.ErrSessionNotFound, http.StatusNotFound},
		{enginegit.ErrBranchNotFound, http.StatusNotFound},
		{tree.ErrUnknownNode, http.StatusNotFound},
		{enginesearch.ErrBadPattern, http.StatusBadRequest},
		{enginesearch.ErrPathOutsideWorkspace, http.StatusBadRequest},
		{safepath.ErrPathEscapesWorkspace, http.StatusBadRequest},
		{safepath.ErrNotAbsolute, http.StatusBadRequest},
		{safepath.ErrDanglingSymlink, http.StatusBadRequest},
		{problem.ErrInvalidArgument, http.StatusBadRequest},
		{problem.ErrUnauthorized, http.StatusUnauthorized},
		{enginegit.ErrNoRemote, http.StatusBadRequest},
		{safepath.ErrFileTooLarge, http.StatusRequestEntityTooLarge},
		{enginegit.ErrAuthFailed, http.StatusForbidden},
		{domain.ErrHostDocumentNeedsLocalTransport, http.StatusForbidden},
		{domain.ErrDaemonStateDocument, http.StatusForbidden},
		{engineterminal.ErrCommandNotFound, http.StatusFailedDependency},
		{problem.ErrFailedDependency, http.StatusFailedDependency},
		{problem.ErrUnprocessable, http.StatusUnprocessableEntity},
		{problem.ErrTimeout, http.StatusGatewayTimeout},
		{problem.ErrBadGateway, http.StatusBadGateway},
		{problem.ErrUnavailable, http.StatusServiceUnavailable},
		{problem.ErrLocked, http.StatusConflict},
		{problem.ErrConflict, http.StatusConflict},
		{enginesearch.ErrLocked, http.StatusConflict},
		{domain.ErrWorkAtRisk, http.StatusConflict},
		{domain.ErrNoRepository, http.StatusConflict},
		{enginegit.ErrConflict, http.StatusConflict},
		{enginegit.ErrDirtyTree, http.StatusConflict},
		{enginegit.ErrRejectedNonFastForward, http.StatusConflict},
		{enginegit.ErrNothingToCommit, http.StatusConflict},
		{enginegit.ErrStaleHunk, http.StatusConflict},
		{enginegit.ErrHasChildren, http.StatusConflict},
		{enginegit.ErrBranchAlreadyExists, http.StatusConflict},
		{enginegit.ErrNonFastForward, http.StatusConflict},
	}
	for _, tc := range cases {
		t.Run(tc.err.Error(), func(t *testing.T) {
			assert.Equal(t, tc.status, problem.CodeOf(tc.err).Status())
			wrapped := fmt.Errorf("agent chat folder: move f1: %w", tc.err)
			assert.Equal(t, tc.status, problem.CodeOf(wrapped).Status())
			assert.Equal(t, wantMessage(tc.err, wrapped), problem.Of(wrapped).Message)
		})
	}
}

func TestCodeOf_PriorityAtTheMultiWrapSites(t *testing.T) {
	raw := errors.New("raw")
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"ingress telemetry", fmt.Errorf("agent: telemetry: %w: %w", problem.ErrUnprocessable, raw), http.StatusUnprocessableEntity},
		{"branch review search", fmt.Errorf("branch review: search: %w: %w", problem.ErrInvalidArgument, enginesearch.ErrBadPattern), http.StatusBadRequest},
		{"branch review lookup", fmt.Errorf("%w: %w", problem.ErrNotFound, asynxmodels.ErrNotFound), http.StatusNotFound},
		{"answer desk decide", fmt.Errorf("%w: %w", problem.ErrInvalidArgument, raw), http.StatusBadRequest},
		{"provider", fmt.Errorf("agent: provider %q: %w: %w", "p", problem.ErrInvalidArgument, problem.ErrUnprocessable), http.StatusBadRequest},
		{"chat get", fmt.Errorf("%w: %w", asynxmodels.ErrPipelineFailed, problem.ErrNotFound), http.StatusNotFound},
		{"set order", fmt.Errorf("set order: %w: %w", raw, asynxmodels.ErrValidation), http.StatusUnprocessableEntity},
		{"queue full under a conflict", fmt.Errorf("%w: %w", problem.ErrConflict, asynxmodels.ErrQueueFull), http.StatusServiceUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, problem.CodeOf(tc.err).Status())
		})
	}
}

func wantMessage(
	err error,
	wrapped error,
) string {
	if isCategory(err) {
		return wrapped.Error()
	}
	return err.Error()
}

func isCategory(
	err error,
) bool {
	return slices.ContainsFunc(categoryErrors(), func(category error) bool {
		return any(err) == any(category)
	})
}

func categoryErrors() []error {
	return []error{
		problem.ErrNotFound, problem.ErrUnauthorized, problem.ErrLocked, problem.ErrInvalidArgument,
		problem.ErrUnavailable, problem.ErrConflict, problem.ErrUnprocessable, problem.ErrTimeout,
		problem.ErrBadGateway, problem.ErrFailedDependency,
	}
}
