package request

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
)

func (r *Forwarder[S]) rawRequest(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	method string,
	params any,
) (
	raw json.RawMessage,
	err error,
) {
	raw, ok, err := r.request(ctx, cwd, worktreePath, filePath, method, params)
	if err != nil || !ok {
		return nil, err
	}
	return raw, nil
}

func (r *Forwarder[S]) request(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	method string,
	params any,
) (
	raw json.RawMessage,
	ok bool,
	err error,
) {
	ok, err = r.Serve(ctx, cwd, worktreePath, filePath, func(
		reqCtx context.Context,
		srv S,
	) (requestErr error) {
		raw, requestErr = srv.Request(reqCtx, method, params)
		return requestErr
	})
	if err != nil {
		return nil, false, fmt.Errorf("lsp: %s: %w", method, err)
	}
	return raw, ok, nil
}

func (r *Forwarder[S]) Serve(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
	fn func(reqCtx context.Context, srv S) error,
) (
	served bool,
	err error,
) {
	srv, found, err := r.Acquire(ctx, cwd, worktreePath, filePath)
	if err != nil || !found {
		return false, err
	}
	defer r.ReleaseFile(ctx, cwd, filePath)

	reqCtx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	return true, fn(reqCtx, srv)
}

func (r *Forwarder[S]) Acquire(
	ctx context.Context,
	cwd string,
	worktreePath string,
	filePath string,
) (
	srv S,
	found bool,
	err error,
) {
	srv, err = r.mgr.ServerForFile(ctx, cwd, worktreePath, filePath)
	if errors.Is(err, manager.ErrNoServer) {
		return srv, false, nil
	}
	return srv, err == nil, err
}

func (r *Forwarder[S]) Running(
	cwd string,
	filePath string,
) (
	srv S,
	found bool,
	err error,
) {
	srv, err = r.mgr.RunningServerForFile(cwd, filePath)
	if errors.Is(err, manager.ErrNoServer) {
		return srv, false, nil
	}
	return srv, err == nil, err
}

func (r *Forwarder[S]) ReleaseFile(
	ctx context.Context,
	cwd string,
	filePath string,
) {
	spec, ok := r.reg.ForFile(filePath)
	if !ok {
		return
	}
	r.mgr.Release(ctx, cwd, spec.LanguageID)
}

func (r *Forwarder[S]) Timeout() time.Duration {
	return r.timeout
}
