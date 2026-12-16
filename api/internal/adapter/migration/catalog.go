package migration

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const (
	StepLedgerLayout = 9
	StepSpaces       = 14
	StepFolders      = 15
	StepThreads      = 16
	StepSplitViewDB  = 17
	StepThreadData   = 18
	StepHandOff      = 19
	StepDrop         = 20
	StepLayout       = 21
)

const (
	legacyLayout  = 1
	currentLayout = 2
	viewDBFile    = "view.db"
)

func Catalog() (
	*migrate.Catalog,
	error,
) {
	cat, err := migrate.NewCatalog(steps()...)
	if err != nil {
		return nil, fmt.Errorf("migration: catalog: %w", err)
	}
	return cat, nil
}

func importSteps() (
	numbers []int,
) {
	return []int{StepSpaces, StepFolders, StepThreads, StepSplitViewDB, StepThreadData, StepHandOff, StepDrop}
}

func shellFiles() (
	files []string,
) {
	return []string{
		"shell/settings.json",
		"shell/layout.json",
		"shell/review-viewed.json",
		"shell/sidebar.json",
	}
}

func threadFiles() (
	files []string,
) {
	return []string{
		"chats/*/relay",
		"chats/*/prompt-requests",
		"projects/*/*/workspaces/*/storages",
		"projects/*/workspaces/*/storages",
	}
}

func steps() (
	catalog []migrate.Step,
) {
	return []migrate.Step{
		{
			Number: StepLedgerLayout,
			Name:   "ledger-layout",
			Phase:  migrate.PreOpen,
			From:   0,
			To:     legacyLayout,
			Plan:   planLedgerLayout,
		},
		recurring(preOpenStep(StepChatLedger, chatLedgerStepName, legacyLayout, Plan)),
		recurring(preOpenStep(StepRetireLegacy, "retire-legacy", legacyLayout, planRetire)),
		preOpenStep(StepOwnerOnly, "owner-only", legacyLayout, planOwnerOnly),
		importStepOf(StepSpaces, "spaces", "projects → spaces", shellFiles()),
		importStepOf(StepFolders, "folders", "repos and workspaces → owned folders", nil),
		importStepOf(StepThreads, "threads", "chats → threads and placements", nil),
		importStepWith(StepSplitViewDB, "split-view-db", PlanSplit),
		importStepOf(StepThreadData, "thread-data", "chats/<id> and terminal buffers → threads/<id>", threadFiles()),
		importStepOf(StepHandOff, "hand-off", "git facts → hand-off records for owner git", nil),
		importStepOf(StepDrop, "drop", "git-only fields and review tables dropped", nil),
		{
			Number: StepLayout,
			Name:   "layout",
			Phase:  migrate.PreOpen,
			From:   legacyLayout,
			To:     currentLayout,
			Plan:   staticPlan(migrate.Plan{}),
		},
	}
}

func importStepOf(
	number int,
	name string,
	subject string,
	backsUp []string,
) (
	step migrate.Step,
) {
	return importStepWith(number, name, importPlan(subject, backsUp))
}

func importStepWith(
	number int,
	name string,
	plan planFunc,
) (
	step migrate.Step,
) {
	return migrate.Step{
		Number: number,
		Name:   name,
		Phase:  migrate.PostOpen,
		From:   currentLayout,
		To:     currentLayout,
		Plan:   plan,
	}
}

func importPlan(
	subject string,
	backsUp []string,
) (
	plan planFunc,
) {
	return func(
		_ context.Context,
		env migrate.Env,
	) (
		migrate.Plan,
		error,
	) {
		present, err := legacyStorePresent(env.Home)
		if err != nil || !present {
			return migrate.Plan{}, err
		}
		return migrate.Plan{
			Actions:       []migrate.Action{{Kind: migrate.Convert, Subject: subject, Count: migrate.Unknown}},
			RewritesState: true,
			BacksUp:       backsUp,
		}, nil
	}
}

func planLedgerLayout(
	context.Context,
	migrate.Env,
) (
	migrate.Plan,
	error,
) {
	return migrate.Plan{Actions: []migrate.Action{{Kind: migrate.Record, Subject: "LAYOUT 0 -> 1", Count: 1}}}, nil
}

func legacyStorePresent(
	h home.Home,
) (
	bool,
	error,
) {
	_, err := os.Stat(filepath.Join(h.State(), viewDBFile))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("migration: %s: %w", viewDBFile, err)
	}
	return true, nil
}

func legacyImportLive(
	h home.Home,
) (
	bool,
	error,
) {
	present, err := legacyStorePresent(h)
	if err != nil || present {
		return present, err
	}
	_, err = os.Stat(targetPath(h, spaceFile))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("migration: %s: %w", spaceFile, err)
	}
	return true, nil
}
