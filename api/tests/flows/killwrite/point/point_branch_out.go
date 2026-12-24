package point

import (
	"context"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"

	"github.com/google/uuid"
)

const (
	promptPathFmt   = "/v1/spaces/%s/threads/%s/prompts"
	textKey         = "text"
	clientRequest   = "clientRequestId"
	branchOutPrompt = "branch out"
)

func branchOut() world.Point {
	return world.Point{
		Name: BranchOut,
		Acks: func(error) bool { return false },
		Seed: func(
			ctx context.Context,
			w *world.World,
		) (
			world.Scenario,
			error,
		) {
			scenario, err := w.RepoSpace(ctx)
			if err != nil {
				return world.Scenario{}, err
			}
			scenario.Thread = uuid.NewString()
			if err = w.CreateThread(ctx, scenario.Space, scenario.Thread, scenario.Repo); err != nil {
				return world.Scenario{}, err
			}
			if err = w.Provisioned(ctx, scenario); err != nil {
				return world.Scenario{}, err
			}
			return w.Remember(ctx, scenario)
		},
		Fire: func(
			ctx context.Context,
			w *world.World,
			scenario world.Scenario,
		) error {
			body := map[string]string{
				textKey:           branchOutPrompt,
				clientRequest:     uuid.NewString(),
				world.ProviderKey: world.ProviderClaude,
			}
			return w.Session.Send(ctx, http.MethodPost, fmt.Sprintf(promptPathFmt, scenario.Space, scenario.Thread), body, nil)
		},
		Applied: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) bool {
			record, _ := snap.Record(scenario.Thread)
			placed, _ := snap.Thread(scenario.Thread)
			moved := placed.Folder != scenario.Repo
			return snap.OwnedFolders(world.GitExtension) > scenario.Worktrees && !record.Working && moved
		},
		Intact: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) error {
			if snap.OwnedFolders(world.GitExtension) > scenario.Worktrees+1 {
				return fmt.Errorf("worktrees %d, was %d: %w", snap.OwnedFolders(world.GitExtension), scenario.Worktrees, snapshot.ErrDuplicate)
			}
			if !hasThread(scenario, snap) {
				return fmt.Errorf("thread %s: %w", scenario.Thread, world.ErrNoThread)
			}
			return nil
		},
	}
}
