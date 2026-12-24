package legacyhome

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyhome/placementlog"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot/classifier"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	WorkspaceDBFile = "workspace.db"
	chatEventsFile  = "agent_chat.db"
	treeEventsFile  = "tree.db"
	nodeEventsFile  = "node.db"
)

type space struct {
	snapshot snapshot.Snapshot
	read     bool
}

func NewSpace() snapshot.Source {
	return &space{}
}

func (s *space) Snapshot(
	ctx context.Context,
	h home.Home,
) (
	snap snapshot.Snapshot,
	err error,
) {
	if s.read {
		return s.snapshot, nil
	}
	snap, err = readLegacySnapshot(ctx, h)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	s.snapshot, s.read = snap, true
	return snap, nil
}

func readLegacySnapshot(
	ctx context.Context,
	h home.Home,
) (
	snap snapshot.Snapshot,
	err error,
) {
	present, err := location.Present(h)
	if err != nil || !present {
		return snapshot.Snapshot{}, err
	}
	return withLegacyDBs(h, func(
		view *gormdb.DB,
		workspaces *gormdb.DB,
	) (
		snapshot.Snapshot,
		error,
	) {
		return classify(ctx, h, newRecords(view, workspaces))
	})
}

func classify(
	ctx context.Context,
	h home.Home,
	records *records,
) (
	snap snapshot.Snapshot,
	err error,
) {
	events := placementlog.NewEvent(
		filepath.Join(h.Events(), chatEventsFile),
		filepath.Join(h.Events(), treeEventsFile),
	)
	read, err := readHome(ctx, records, events)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	if err = readOlderPlacements(ctx, h, records, &read); err != nil {
		return snapshot.Snapshot{}, err
	}
	if err = rescueUnread(ctx, h, events, &read); err != nil {
		return snapshot.Snapshot{}, err
	}
	implyPlaces(&read)
	return classifier.Classify(read), nil
}

func withLegacyDBs(
	h home.Home,
	read func(
		view *gormdb.DB,
		workspaces *gormdb.DB,
	) (snapshot.Snapshot, error),
) (
	snap snapshot.Snapshot,
	err error,
) {
	view, err := storesqlite.OpenDB(location.ViewPath(h))
	if err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("migration: open %s: %w", location.ViewFile, err)
	}
	defer func() { err = errors.Join(err, location.Close(view)) }()
	if err = os.MkdirAll(h.Store(), location.StoreDirMode); err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("migration: create the store directory: %w", err)
	}
	workspaces, err := storesqlite.OpenDB(filepath.Join(h.Store(), WorkspaceDBFile))
	if err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("migration: open %s: %w", WorkspaceDBFile, err)
	}
	defer func() { err = errors.Join(err, location.Close(workspaces)) }()
	return read(view, workspaces)
}

func readHome(
	ctx context.Context,
	records interface {
		Projects(ctx context.Context) ([]legacy.Project, error)
		Workspaces(ctx context.Context) ([]legacy.Workspace, error)
		Repos(ctx context.Context) ([]legacy.Repository, error)
	},
	events interface {
		Chats(ctx context.Context) (chats []tree.Chat, unread []string, err error)
		Nodes(ctx context.Context) ([]tree.Node, error)
		Folders(ctx context.Context) ([]tree.Folder, error)
	},
) (
	legacyFacts snapshot.Home,
	err error,
) {
	if legacyFacts.Projects, err = records.Projects(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy projects: %w", err)
	}
	if legacyFacts.Workspaces, err = records.Workspaces(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy workspaces: %w", err)
	}
	if legacyFacts.Repos, err = records.Repos(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy repos: %w", err)
	}
	if legacyFacts.Chats, legacyFacts.UnreadChats, err = events.Chats(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy chats: %w", err)
	}
	if legacyFacts.Nodes, err = events.Nodes(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy nodes: %w", err)
	}
	if legacyFacts.Folders, err = events.Folders(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy folders: %w", err)
	}
	return legacyFacts, nil
}

func rescueUnread(
	ctx context.Context,
	h home.Home,
	events interface {
		Places(ctx context.Context) (map[string]tree.Placement, error)
	},
	facts *snapshot.Home,
) error {
	if len(facts.UnreadChats) == 0 {
		return nil
	}
	records, err := readLegacyChats(ctx, h)
	if err != nil {
		return err
	}
	places, err := events.Places(ctx)
	if err != nil {
		return fmt.Errorf("migration: legacy places: %w", err)
	}
	keepUnread(records, places, facts)
	return nil
}

func keepUnread(
	records []legacy.ChatRecord,
	places map[string]tree.Placement,
	facts *snapshot.Home,
) {
	recorded := map[string]string{}
	for _, record := range records {
		recorded[record.ID] = record.WorkspaceRef
	}
	facts.UnreadChats = slices.DeleteFunc(facts.UnreadChats, func(id string) bool {
		workspace, known := recorded[id]
		if known {
			facts.Chats = append(facts.Chats, tree.Chat{ID: id, Workspace: workspace, Placement: places[id]})
		}
		return known
	})
}

func implyPlaces(
	facts *snapshot.Home,
) {
	implyRepoParents(facts)
	homes := map[string]bool{}
	for _, w := range facts.Workspaces {
		homes[w.ID] = w.Kind == legacy.KindHome
	}
	for i := range facts.Chats {
		chat := &facts.Chats[i]
		if chat.Placement.ParentID == "" && !homes[chat.Workspace] {
			chat.Placement.ParentID = chat.Workspace
		}
	}
}

func implyRepoParents(
	facts *snapshot.Home,
) {
	held := map[string]int{}
	for i, n := range facts.Nodes {
		held[n.ID] = i
	}
	for _, row := range repoRows(facts) {
		at, placed := held[row.ID]
		if !placed {
			facts.Nodes = append(facts.Nodes, row)
			continue
		}
		if facts.Nodes[at].ParentID == "" {
			facts.Nodes[at].ParentID = row.ParentID
		}
	}
}

func repoRows(
	facts *snapshot.Home,
) (
	rows []tree.Node,
) {
	for _, w := range facts.Workspaces {
		if w.Kind != legacy.KindHome && w.RepositoryID != "" {
			rows = append(rows, tree.Node{ID: w.ID, Kind: tree.KindWorkspace, ParentID: w.RepositoryID})
		}
	}
	for _, f := range facts.Folders {
		if f.RepositoryID != "" {
			rows = append(rows, tree.Node{ID: f.ID, Kind: tree.KindFolder, ParentID: f.RepositoryID})
		}
	}
	return rows
}

func readOlderPlacements(
	ctx context.Context,
	h home.Home,
	folders interface {
		OlderFolders(ctx context.Context) ([]tree.Folder, error)
	},
	facts *snapshot.Home,
) (
	err error,
) {
	_, err = os.Stat(filepath.Join(h.Events(), treeEventsFile))
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if facts.Nodes, err = placementlog.ReadNodes(ctx, filepath.Join(h.Events(), nodeEventsFile)); err != nil {
		return fmt.Errorf("migration: legacy nodes: %w", err)
	}
	if facts.Folders, err = folders.OlderFolders(ctx); err != nil {
		return fmt.Errorf("migration: legacy folders: %w", err)
	}
	placeChatsByNodes(facts)
	return nil
}

func placeChatsByNodes(
	facts *snapshot.Home,
) {
	nodes := map[string]tree.Node{}
	for _, n := range facts.Nodes {
		nodes[n.ID] = n
	}
	for i := range facts.Chats {
		n, placed := nodes[facts.Chats[i].ID]
		if placed && n.Kind == tree.KindChat {
			facts.Chats[i].Placement = tree.Placement{ParentID: n.ParentID, Order: n.Order}
		}
	}
}
