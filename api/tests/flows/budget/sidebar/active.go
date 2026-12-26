package sidebar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

const (
	gitStatusPath = "/v1/ext/git/status"
	oneLine       = "+1"
	pushTimeout   = 2 * time.Minute
	restTimeout   = 5 * time.Minute
	activeDetail  = "larger of instance memory %s and engine RSS growth %s since git was idle beside its worktrees; %d live instances, %d subtitles pushed"
)

var errNotActive = errors.New("budget: git has no live instance, or one failed")

type gitStatus struct {
	Instances int    `json:"instances"`
	Memory    int64  `json:"memoryBytes"`
	Crashes   int    `json:"crashes"`
	LastLimit string `json:"lastLimit"`
}

func readStatus(
	ctx context.Context,
	open session.Session,
) (
	status gitStatus,
	err error,
) {
	read, err := open.Call(ctx, binding.Request{Method: http.MethodGet, Path: gitStatusPath})
	if err != nil {
		return status, fmt.Errorf("git status: %w", err)
	}
	var raw json.RawMessage
	if err = read.Data(&raw); err != nil {
		return status, fmt.Errorf("git status: %w", err)
	}
	if err = json.Unmarshal(raw, &status); err != nil {
		return status, fmt.Errorf("git status: %w", err)
	}
	return status, nil
}

func gitAtRest(
	ctx context.Context,
	held sidebar,
) error {
	ctx, cancel := context.WithTimeout(ctx, restTimeout)
	defer cancel()
	return session.Until(ctx, "git to have no live instance", func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		status, err := readStatus(ctx, held.open)
		return status.Instances == 0, err
	})
}

func gitActive(
	ctx context.Context,
	held sidebar,
) (
	verdict limit.Verdict,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()
	rows, err := session.ReadTree(ctx, held.open, held.where.Space)
	if err != nil {
		return verdict, fmt.Errorf("git active: %w", err)
	}
	if rows.Rows() < activeRows {
		return verdict, fmt.Errorf("git active: %d rows: %w", rows.Rows(), errShortSidebar)
	}
	for _, tree := range held.trees {
		if err = tree.change(); err != nil {
			return verdict, fmt.Errorf("git active: %w", err)
		}
	}
	peak, resident := gitStatus{}, int64(0)
	err = session.Until(ctx, "every worktree subtitle", func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		status, statusErr := readStatus(ctx, held.open)
		if statusErr != nil {
			return false, statusErr
		}
		peak = highest(peak, status)
		now, residentErr := held.open.Resident(ctx)
		if residentErr != nil {
			return false, residentErr
		}
		resident = max(resident, now)
		decorated, readErr := session.ReadDecorations(ctx, held.open, held.where.Space)
		if readErr != nil {
			return false, readErr
		}
		said, sayErr := decorated.Saying(oneLine)
		return covers(said, held.trees), sayErr
	})
	if err != nil {
		return verdict, fmt.Errorf("git active: %w", err)
	}
	return activeVerdict(peak, resident-held.baseline, len(held.trees))
}

func activeVerdict(
	peak gitStatus,
	growth int64,
	pushed int,
) (
	verdict limit.Verdict,
	err error,
) {
	failed := peak.Crashes > 0 || peak.LastLimit != ""
	idle := peak.Instances == 0 || peak.Memory == 0
	if failed || idle {
		return verdict, fmt.Errorf("git active: %+v: %w", peak, errNotActive)
	}
	row := limit.GitActive()
	detail := fmt.Sprintf(activeDetail, row.Format(peak.Memory), row.Format(growth), peak.Instances, pushed)
	return limit.Sized(row, max(peak.Memory, growth), detail), nil
}

func highest(
	held gitStatus,
	seen gitStatus,
) gitStatus {
	seen.Instances = max(held.Instances, seen.Instances)
	seen.Memory = max(held.Memory, seen.Memory)
	return seen
}

func covers(
	folders []string,
	trees []worktree,
) bool {
	return !slices.ContainsFunc(trees, func(tree worktree) bool {
		return !slices.Contains(folders, tree.folder)
	})
}

func gitTrouble(
	ctx context.Context,
	open session.Session,
) error {
	status, err := readStatus(ctx, open)
	if err != nil {
		return err
	}
	return fmt.Errorf("git extension reports %+v: %w", status, errNotActive)
}
