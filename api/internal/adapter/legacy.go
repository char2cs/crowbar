package adapter

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"

	asynxModels "github.com/char2cs/asynx/models"
	gormdb "gorm.io/gorm"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	viewDBName = "view.db"
)

const (
	workspaceDBName    = "workspace.db"
	reviewThreadDBName = "review_thread.db"
	agentChatDBName    = "agent_chat.db"
	treeDBName         = "tree.db"
)

const (
	workspaceSnapshotDBName    = "workspace_snapshots.db"
	reviewThreadSnapshotDBName = "review_thread_snapshots.db"
	agentChatSnapshotDBName    = "agent_chat_snapshots.db"
	treeSnapshotDBName         = "tree_snapshots.db"
)

type legacyStores struct {
	reviewThreadES asynxModels.Store
	reviewThreadSS asynxModels.SnapshotStore

	workspaceEventStore    asynxModels.Store
	workspaceSnapshotStore asynxModels.SnapshotStore
	workspaceStoreDB       *gormdb.DB
	reviewThreadView       *gormdb.DB
	agentChatEventStore    asynxModels.Store
	agentChatSnapshotStore asynxModels.SnapshotStore
	agentChatStoreDB       *gormdb.DB
	treeEventStore         asynxModels.Store
	treeSnapshotStore      asynxModels.SnapshotStore
	chatLedgerDB           *gormdb.DB

	globalView *gormdb.DB

	globalClosers []io.Closer
}

func openLegacy(
	o *opens,
	h home.Home,
) *legacyStores {
	eventsDir, storeDir := h.Events(), h.Store()

	reviewThreadES := o.eventStore(eventsDir, reviewThreadDBName, "review thread event store")
	reviewThreadSS := o.snapshotStore(eventsDir, reviewThreadSnapshotDBName, "review thread snapshot store")
	workspaceEventStore := o.eventStore(eventsDir, workspaceDBName, "workspace event store")
	workspaceSnapshotStore := o.snapshotStore(eventsDir, workspaceSnapshotDBName, "workspace snapshot store")
	workspaceStoreDB := o.viewDB(storeDir, workspaceDBName, "workspace store db")
	reviewThreadView := o.viewDB(storeDir, reviewThreadDBName, "review thread view")
	agentChatEventStore := o.eventStore(eventsDir, agentChatDBName, "agent chat event store")
	agentChatSnapshotStore := o.snapshotStore(eventsDir, agentChatSnapshotDBName, "agent chat snapshot store")
	agentChatStoreDB := o.viewDB(storeDir, agentChatDBName, "agent chat store db")
	treeEventStore := o.eventStore(eventsDir, treeDBName, "tree event store")
	treeSnapshotStore := o.snapshotStore(eventsDir, treeSnapshotDBName, "tree snapshot store")
	chatLedgerDB := o.chatLedgerDB(h)
	globalView := o.viewDB(h.State(), viewDBName, "global view")

	return &legacyStores{
		reviewThreadES:         reviewThreadES,
		reviewThreadSS:         reviewThreadSS,
		workspaceEventStore:    workspaceEventStore,
		workspaceSnapshotStore: workspaceSnapshotStore,
		workspaceStoreDB:       workspaceStoreDB,
		reviewThreadView:       reviewThreadView,
		agentChatEventStore:    agentChatEventStore,
		agentChatSnapshotStore: agentChatSnapshotStore,
		agentChatStoreDB:       agentChatStoreDB,
		treeEventStore:         treeEventStore,
		treeSnapshotStore:      treeSnapshotStore,
		chatLedgerDB:           chatLedgerDB,
		globalView:             globalView,
		globalClosers:          collectClosers(reviewThreadES, reviewThreadSS),
	}
}

func (c *legacyStores) ReviewThreadES() asynxModels.Store {
	return c.reviewThreadES
}

func (c *legacyStores) ReviewThreadSS() asynxModels.SnapshotStore {
	return c.reviewThreadSS
}

func (c *legacyStores) ReviewThreadView() *gormdb.DB {
	return c.reviewThreadView
}

func (c *legacyStores) WorkspaceES() asynxModels.Store {
	return c.workspaceEventStore
}

func (c *legacyStores) WorkspaceSS() asynxModels.SnapshotStore {
	return c.workspaceSnapshotStore
}

func (c *legacyStores) WorkspaceView() *gormdb.DB {
	return c.workspaceStoreDB
}

func (c *legacyStores) AgentChatES() asynxModels.Store {
	return c.agentChatEventStore
}

func (c *legacyStores) AgentChatSS() asynxModels.SnapshotStore {
	return c.agentChatSnapshotStore
}

func (c *legacyStores) AgentChatReadDB() *gormdb.DB {
	return c.agentChatStoreDB
}

func (c *legacyStores) TreeES() asynxModels.Store {
	return c.treeEventStore
}

func (c *legacyStores) TreeSS() asynxModels.SnapshotStore {
	return c.treeSnapshotStore
}

func (c *legacyStores) GlobalView() *gormdb.DB {
	return c.globalView
}

func (c *legacyStores) close() error {
	var errs []error

	closeEach(&errs, "workspace store db", &c.workspaceStoreDB, closeViewDB)
	closeEach(&errs, "review thread view", &c.reviewThreadView, closeViewDB)
	closeEach(&errs, "agent chat store db", &c.agentChatStoreDB, closeViewDB)
	closeEach(&errs, "chat ledger db", &c.chatLedgerDB, closeViewDB)
	closeEach(&errs, "global view", &c.globalView, closeViewDB)

	closeEach(&errs, "workspace event store", &c.workspaceEventStore, closeEventStore)
	closeEach(&errs, "workspace snapshot store", &c.workspaceSnapshotStore, closeSnapshotStore)
	closeEach(&errs, "agent chat event store", &c.agentChatEventStore, closeEventStore)
	closeEach(&errs, "agent chat snapshot store", &c.agentChatSnapshotStore, closeSnapshotStore)
	closeEach(&errs, "tree event store", &c.treeEventStore, closeEventStore)
	closeEach(&errs, "tree snapshot store", &c.treeSnapshotStore, closeSnapshotStore)

	for _, cl := range c.globalClosers {
		if err := cl.Close(); err != nil {
			errs = append(errs, fmt.Errorf("adapter: close global event store: %w", err))
		}
	}
	c.globalClosers = nil
	return errors.Join(errs...)
}

func closeEach[T comparable](errs *[]error, what string, field *T, close func(T) error) {
	var zero T
	if *field == zero {
		return
	}
	if err := close(*field); err != nil {
		*errs = append(*errs, fmt.Errorf("adapter: close %s: %w", what, err))
	}
	*field = zero
}

func collectClosers(
	values ...any,
) []io.Closer {
	closers := make([]io.Closer, 0, len(values))
	for _, v := range values {
		if cl, ok := v.(io.Closer); ok {
			closers = append(closers, cl)
		}
	}
	return closers
}

func (c *legacyStores) ChatLedgerDB() *gormdb.DB {
	return c.chatLedgerDB
}

func (o *opens) chatLedgerDB(h home.Home) *gormdb.DB {
	return openOne(o, "chat ledger db", func() (*gormdb.DB, error) {
		return storesqlite.OpenDB(filepath.Join(h.Store(), ledgerstore.FileName))
	}, closeViewDB)
}
