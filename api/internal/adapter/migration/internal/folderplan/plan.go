package folderplan

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/count"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	ownershippkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/ownership"
	parentpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/parent"
	rowpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	snapshotpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/spaceplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	ownedKeyPrefix = "owned:"
	gitExtension   = "git"
)

type Plan struct {
	home      home.Home
	Snapshot  snapshotpkg.Snapshot
	Owner     folder.Owner
	Spaces    spaceplan.Folders
	Repos     map[string]workspace.Repository
	Works     map[string]workspace.Workspace
	Checkouts map[string]workspace.Workspace
	Placed    parentpkg.Folder
	states    ownershippkg.States
	threads   ownershippkg.Threads
	SpaceIDs  []string
}

func Folders(
	h home.Home,
	snapshot snapshotpkg.Snapshot,
	chats []chat.Record,
) (
	items []Item,
	err error,
) {
	plan, err := New(h, snapshot, chats)
	if err != nil {
		return nil, err
	}
	return plan.Items()
}

func New(
	h home.Home,
	snapshot snapshotpkg.Snapshot,
	chats []chat.Record,
) (
	plan Plan,
	err error,
) {
	extension, err := domainextension.NewID(gitExtension)
	if err != nil {
		return Plan{}, fmt.Errorf("migration: folders: owner: %w", err)
	}
	plan = Plan{
		home:      h,
		Snapshot:  snapshot,
		Owner:     folder.ExtensionOwner(extension),
		Repos:     map[string]workspace.Repository{},
		Works:     map[string]workspace.Workspace{},
		Checkouts: map[string]workspace.Workspace{},
		threads:   ownershippkg.NewFolderThreads(chats),
	}
	plan.index()
	plan.assign()
	return plan, nil
}

func (p *Plan) index() {
	for _, r := range p.Snapshot.Home.Repos {
		p.Repos[r.ID] = r
	}
	for _, w := range p.Snapshot.Home.Workspaces {
		p.Works[w.ID] = w
		if mergedCheckout(w) {
			p.Checkouts[w.RepositoryID] = w
		}
	}
}

func (p *Plan) assign() {
	outside := map[string]workspace.Repository{}
	roots := map[string]string{}
	for _, project := range p.Snapshot.Home.Projects {
		roots[project.ID] = project.Path
		p.SpaceIDs = append(p.SpaceIDs, project.ID)
	}
	for _, r := range spaceplan.OutsideRepos(p.Snapshot) {
		outside[r.ID] = r
		roots[r.ID] = r.Path
		p.SpaceIDs = append(p.SpaceIDs, r.ID)
	}
	nodes, folders := treeIndex(p.Snapshot)
	p.Spaces = spaceplan.Folders{Nodes: nodes, Folders: folders, Outside: outside}
	owner := p.ownership()
	parents := parentpkg.NewSpace(p.Snapshot.Home, nodes, map[string]workspace.Repository{}, owner)
	p.Placed = parentpkg.NewFolder(parents, p.Snapshot, nodes)
	p.states = ownershippkg.States{CrowbarHome: p.home.Root(), Roots: roots}
}

func treeIndex(
	snapshot snapshotpkg.Snapshot,
) (
	nodes map[string]node.Node,
	folders map[string]node.Folder,
) {
	nodes = map[string]node.Node{}
	folders = map[string]node.Folder{}
	for _, t := range snapshot.Trees {
		for id, n := range t.Nodes {
			nodes[id] = n
		}
		for id, f := range t.Folders {
			folders[id] = f
		}
	}
	return nodes, folders
}

func (p *Plan) ownership() (
	owner map[string]string,
) {
	owner = map[string]string{}
	for _, row := range p.Spaces.Selected(p.Snapshot.Rows) {
		p.claim(owner, row)
	}
	for _, row := range p.Snapshot.Rows {
		if p.foldered(row) && spaceplan.Shown(row.Fate) {
			p.claim(owner, row)
		}
	}
	return owner
}

func (p *Plan) claim(
	owner map[string]string,
	row rowpkg.Row,
) {
	if space := p.Spaces.SpaceOf(row.ID, row.ProjectID); slices.Contains(p.SpaceIDs, space) {
		owner[row.ID] = space
	}
}

func (p Plan) foldered(
	row rowpkg.Row,
) (
	carried bool,
) {
	if slices.Contains(repoClasses(), row.Class) {
		return true
	}
	w := p.Works[row.ID]
	return slices.Contains(workspaceClasses(), row.Class) && w.Kind != workspace.KindHome && !mergedCheckout(w)
}

func repoClasses() (
	classes []rowpkg.Class,
) {
	return []rowpkg.Class{rowpkg.ClassRepo, rowpkg.ClassRepoInUserFolder, rowpkg.ClassRepoOutsidePath, rowpkg.ClassDeletingRepo}
}

func workspaceClasses() (
	classes []rowpkg.Class,
) {
	return []rowpkg.Class{rowpkg.ClassProvisioned, rowpkg.ClassHeldPlaceholder, rowpkg.ClassUnheldPlaceholder, rowpkg.ClassWorkspaceUnderChat}
}

func mergedCheckout(
	w workspace.Workspace,
) (
	merged bool,
) {
	return w.Kind != workspace.KindHome &&
		w.Status != workspace.StatusDeleted &&
		w.IsDefault &&
		w.Provisioning == workspace.Shared
}

func (p Plan) Items() (
	items []Item,
	err error,
) {
	userPlan, err := spaceplan.UserFolders(p.Snapshot, p.Spaces.Outside, p.SpaceIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range p.Snapshot.Rows {
		if !p.foldered(row) {
			continue
		}
		item, err := p.ItemOf(row)
		if err != nil {
			return nil, err
		}
		item.Counts = rowpkg.WithRehung(item.Counts, row)
		items = append(items, item)
	}
	for _, b := range userPlan.Beneath {
		items = append(items, userFolderItem(b))
	}
	return orderedOwnedItems(items), nil
}

func (p Plan) ItemOf(
	row rowpkg.Row,
) (
	item Item,
	err error,
) {
	space := p.Spaces.SpaceOf(row.ID, row.ProjectID)
	if !spaceplan.Shown(row.Fate) || !slices.Contains(p.SpaceIDs, space) {
		return skippedOwnedItem(row.ID), nil
	}
	if _, isRepo := p.Repos[row.ID]; isRepo {
		return p.repoItem(row, space)
	}
	return p.workspaceItem(row, space)
}

func (p Plan) repoItem(
	row rowpkg.Row,
	space string,
) (
	item Item,
	err error,
) {
	r := p.Repos[row.ID]
	image, err := repoImage(p.home, r)
	if err != nil {
		return Item{}, err
	}
	f, err := folder.New(r.ID, space, p.Owner, ownershippkg.RepoOwnerKey(r.Path))
	if err != nil {
		return Item{}, fmt.Errorf("migration: folders: repo %s: %w", r.ID, err)
	}
	f.Parent, f.Order = p.Placed.Of(r.ID, space)
	f.Path = r.Path
	f.Style = repoStyle(r)
	owner, mint := p.repoThreads(r)
	item = p.ownedItem(f, owner, mint)
	item.Icon = image
	item.Counts = CountsOf(item, count.RepoFolders)
	return item, nil
}

func (p Plan) repoThreads(
	r workspace.Repository,
) (
	owner thread.ID,
	mint thread.ID,
) {
	checkout, found := p.Checkouts[r.ID]
	if !found {
		return "", ""
	}
	return p.threads.Of(checkout)
}

func (p Plan) workspaceItem(
	row rowpkg.Row,
	space string,
) (
	item Item,
	err error,
) {
	w := p.Works[row.ID]
	r, known := p.Repos[w.RepositoryID]
	if !known {
		return skippedOwnedItem(row.ID), nil
	}
	f, err := folder.New(w.ID, space, p.Owner, ownershippkg.WorkspaceOwnerKey(r.Path, w))
	if err != nil {
		return Item{}, fmt.Errorf("migration: folders: workspace %s: %w", w.ID, err)
	}
	f.Parent, f.Order = p.placement(row, space)
	f.Style = worktreeStyle(w)
	f.State, f.Detached = p.states.Of(w, space)
	owner, mint := p.threads.Of(w)
	item = p.ownedItem(f, owner, mint)
	item.flattened = row.Class == rowpkg.ClassWorkspaceUnderChat
	if ownershippkg.HasOwnPath(w) {
		item.Folder.Path = w.CheckoutPath
		item.Allocation = w.CheckoutPath
	}
	item.Counts = CountsOf(item, workspaceFolderCount(item))
	return item, nil
}

func (p Plan) placement(
	row rowpkg.Row,
	space string,
) (
	parent string,
	order int,
) {
	if row.Class == rowpkg.ClassWorkspaceUnderChat {
		return p.Placed.Flattened(row.ID, space)
	}
	return p.Placed.Of(row.ID, space)
}

func (p Plan) ownedItem(
	f folder.Folder,
	owner thread.ID,
	mint thread.ID,
) (
	item Item,
) {
	return Item{Key: ownedKeyPrefix + f.ID, Folder: folder.Restore(f, p.Owner, owner), Mint: mint}
}

func workspaceFolderCount(
	item Item,
) (
	kind string,
) {
	if item.Allocation != "" {
		return count.PathFolders
	}
	return count.PlaceholderFolders
}

func CountsOf(
	item Item,
	kind string,
) (
	counts migratetally.Counts,
) {
	counts = migratetally.Counts{kind: 1}
	flags := map[string]bool{
		count.MintedThreads:   item.Mint != "",
		count.Allocations:     item.Allocation != "",
		count.DetachedFolders: item.Folder.Detached,
		count.Flattened:       item.flattened,
	}
	for name, set := range flags {
		if set {
			counts[name] = 1
		}
	}
	return counts
}

func skippedOwnedItem(
	id string,
) (
	item Item,
) {
	return Item{Key: spaceplan.SkippedKeyPrefix + id, Counts: migratetally.Counts{count.Skipped: 1}}
}

func orderedOwnedItems(
	items []Item,
) (
	ordered []Item,
) {
	byID := map[string]folder.Folder{}
	for _, item := range items {
		if item.Folder.ID != "" {
			byID[item.Folder.ID] = item.Folder
		}
	}
	depth := map[string]int{}
	for id := range byID {
		depth[id] = spaceplan.DepthOf(id, byID)
	}
	ordered = slices.Clone(items)
	slices.SortStableFunc(ordered, func(
		a Item,
		b Item,
	) int {
		return cmp.Or(
			cmp.Compare(depth[a.Folder.ID], depth[b.Folder.ID]),
			cmp.Compare(a.Folder.Order, b.Folder.Order),
			cmp.Compare(a.Key, b.Key),
		)
	})
	return ordered
}

func userFolderItem(
	b spaceplan.Folder,
) (
	item Item,
) {
	placed := spaceplan.FolderItemOf(b)
	return Item{Key: placed.Key, Counts: placed.Counts, Folder: b.Folder}
}
