package folderplan

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/entitycount"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/ownership"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot/parent"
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
	Snapshot  snapshot.Snapshot
	Owner     folder.Owner
	Spaces    placement.Folders
	Repos     map[string]legacy.Repository
	Works     map[string]legacy.Workspace
	Checkouts map[string]legacy.Workspace
	Placed    parent.Folder
	states    ownership.States
	threads   ownership.Threads
	SpaceIDs  []string
}

func Folders(
	h home.Home,
	snap snapshot.Snapshot,
	chats []legacy.ChatRecord,
) (
	items []Item,
	err error,
) {
	plan, err := New(h, snap, chats)
	if err != nil {
		return nil, err
	}
	return plan.Items()
}

func New(
	h home.Home,
	snap snapshot.Snapshot,
	chats []legacy.ChatRecord,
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
		Snapshot:  snap,
		Owner:     folder.ExtensionOwner(extension),
		Repos:     map[string]legacy.Repository{},
		Works:     map[string]legacy.Workspace{},
		Checkouts: map[string]legacy.Workspace{},
		threads:   ownership.NewFolderThreads(chats),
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
	outside := map[string]legacy.Repository{}
	roots := map[string]string{}
	for _, project := range p.Snapshot.Home.Projects {
		roots[project.ID] = project.Path
		p.SpaceIDs = append(p.SpaceIDs, project.ID)
	}
	for _, r := range placement.OutsideRepos(p.Snapshot) {
		outside[r.ID] = r
		roots[r.ID] = r.Path
		p.SpaceIDs = append(p.SpaceIDs, r.ID)
	}
	nodes, folders := treeIndex(p.Snapshot)
	p.Spaces = placement.Folders{Nodes: nodes, Folders: folders, Outside: outside}
	owner := p.ownership()
	parents := parent.NewSpace(p.Snapshot.Home, nodes, map[string]legacy.Repository{}, owner)
	p.Placed = parent.NewFolder(parents, p.Snapshot, nodes)
	p.states = ownership.States{CrowbarHome: p.home.Root(), Roots: roots}
}

func treeIndex(
	snap snapshot.Snapshot,
) (
	nodes map[string]tree.Node,
	folders map[string]tree.Folder,
) {
	nodes = map[string]tree.Node{}
	folders = map[string]tree.Folder{}
	for _, t := range snap.Trees {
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
		if p.foldered(row) && placement.Shown(row.Fate) {
			p.claim(owner, row)
		}
	}
	return owner
}

func (p *Plan) claim(
	owner map[string]string,
	row snapshot.Row,
) {
	if space := p.Spaces.SpaceOf(row.ID, row.ProjectID); slices.Contains(p.SpaceIDs, space) {
		owner[row.ID] = space
	}
}

func (p Plan) foldered(
	row snapshot.Row,
) (
	carried bool,
) {
	if slices.Contains(repoClasses(), row.Class) {
		return true
	}
	w := p.Works[row.ID]
	return slices.Contains(workspaceClasses(), row.Class) && w.Kind != legacy.KindHome && !mergedCheckout(w)
}

func repoClasses() (
	classes []snapshot.Class,
) {
	return []snapshot.Class{snapshot.ClassRepo, snapshot.ClassRepoInUserFolder, snapshot.ClassRepoOutsidePath, snapshot.ClassDeletingRepo}
}

func workspaceClasses() (
	classes []snapshot.Class,
) {
	return []snapshot.Class{snapshot.ClassProvisioned, snapshot.ClassHeldPlaceholder, snapshot.ClassUnheldPlaceholder, snapshot.ClassWorkspaceUnderChat}
}

func mergedCheckout(
	w legacy.Workspace,
) (
	merged bool,
) {
	return w.Kind != legacy.KindHome &&
		w.Status != legacy.StatusDeleted &&
		w.IsDefault &&
		w.Provisioning == legacy.Shared
}

func (p Plan) Items() (
	items []Item,
	err error,
) {
	userPlan, err := placement.UserFolders(p.Snapshot, p.Spaces.Outside, p.SpaceIDs)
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
		item.Counts = snapshot.WithRehung(item.Counts, row)
		items = append(items, item)
	}
	for _, b := range userPlan.Beneath {
		items = append(items, userFolderItem(b))
	}
	indexAmongFolders(items, userPlan.Rooted)
	return orderedOwnedItems(items), nil
}

func indexAmongFolders(
	items []Item,
	rooted []placement.Folder,
) {
	later := map[[2]string]int{}
	for _, r := range rooted {
		level := [2]string{r.Folder.Space, r.Folder.Parent}
		later[level] = max(later[level], r.Folder.Order)
	}
	levels := folderOrders(items, rooted)
	for i := range items {
		f := &items[i].Folder
		level := [2]string{f.Space, f.Parent}
		if f.Order < later[level] {
			f.Order, _ = slices.BinarySearch(levels[level], f.Order)
		}
	}
}

func folderOrders(
	items []Item,
	rooted []placement.Folder,
) (
	levels map[[2]string][]int,
) {
	levels = map[[2]string][]int{}
	add := func(f folder.Folder) {
		level := [2]string{f.Space, f.Parent}
		levels[level] = append(levels[level], f.Order)
	}
	for _, r := range rooted {
		add(r.Folder)
	}
	for _, item := range items {
		if item.Folder.ID != "" {
			add(item.Folder)
		}
	}
	for _, orders := range levels {
		slices.Sort(orders)
	}
	return levels
}

func (p Plan) ItemOf(
	row snapshot.Row,
) (
	item Item,
	err error,
) {
	space := p.Spaces.SpaceOf(row.ID, row.ProjectID)
	if !placement.Shown(row.Fate) || !slices.Contains(p.SpaceIDs, space) {
		return skippedOwnedItem(row.ID), nil
	}
	if _, isRepo := p.Repos[row.ID]; isRepo {
		return p.repoItem(row, space)
	}
	return p.workspaceItem(row, space)
}

func (p Plan) repoItem(
	row snapshot.Row,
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
	f, err := folder.New(r.ID, space, p.Owner, ownership.RepoOwnerKey(r.Path))
	if err != nil {
		return Item{}, fmt.Errorf("migration: folders: repo %s: %w", r.ID, err)
	}
	f.Parent, f.Order = p.Placed.Of(r.ID, space)
	f.Path = r.Path
	f.Style = repoStyle(r)
	owner, mint := p.repoThreads(r)
	item = p.ownedItem(f, owner, mint)
	item.Icon = image
	item.Counts = CountsOf(item, entitycount.RepoFolders)
	return item, nil
}

func (p Plan) repoThreads(
	r legacy.Repository,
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
	row snapshot.Row,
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
	f, err := folder.New(w.ID, space, p.Owner, ownership.WorkspaceOwnerKey(r.Path, w))
	if err != nil {
		return Item{}, fmt.Errorf("migration: folders: workspace %s: %w", w.ID, err)
	}
	f.Parent, f.Order = p.placement(row, space)
	f.Style = worktreeStyle(w)
	f.State, f.Detached = p.states.Of(w, space)
	owner, mint := p.threads.Of(w)
	item = p.ownedItem(f, owner, mint)
	item.flattened = row.Class == snapshot.ClassWorkspaceUnderChat
	if ownership.HasOwnPath(w) {
		item.Folder.Path = w.CheckoutPath
		item.Allocation = w.CheckoutPath
	}
	item.Counts = CountsOf(item, workspaceFolderCount(item))
	return item, nil
}

func (p Plan) placement(
	row snapshot.Row,
	space string,
) (
	above string,
	order int,
) {
	if row.Class == snapshot.ClassWorkspaceUnderChat {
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
		return entitycount.PathFolders
	}
	return entitycount.PlaceholderFolders
}

func CountsOf(
	item Item,
	kind string,
) (
	counts migratetally.Counts,
) {
	counts = migratetally.Counts{kind: 1}
	flags := map[string]bool{
		entitycount.MintedThreads:   item.Mint != "",
		entitycount.Allocations:     item.Allocation != "",
		entitycount.DetachedFolders: item.Folder.Detached,
		entitycount.Flattened:       item.flattened,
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
	return Item{Key: placement.SkippedKeyPrefix + id, Counts: migratetally.Counts{entitycount.Skipped: 1}}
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
		depth[id] = placement.DepthOf(id, byID)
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
	b placement.Folder,
) (
	item Item,
) {
	placed := placement.FolderItemOf(b)
	return Item{Key: placed.Key, Counts: placed.Counts, Folder: b.Folder}
}
