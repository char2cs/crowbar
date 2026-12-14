package migration

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

const (
	ownedKeyPrefix = "owned:"
	gitExtension   = "git"
)

type folderPlan struct {
	home      home.Home
	snapshot  LegacySnapshot
	owner     folder.Owner
	spaces    spaceFolders
	repos     map[string]legacyRepository
	works     map[string]legacyWorkspace
	checkouts map[string]legacyWorkspace
	placed    folderParents
	states    folderStates
	threads   folderThreads
	spaceIDs  []string
}

func planFolders(
	h home.Home,
	snapshot LegacySnapshot,
	chats []legacyChatRecord,
) (
	items []folderItem,
	err error,
) {
	plan, err := newFolderPlan(h, snapshot, chats)
	if err != nil {
		return nil, err
	}
	return plan.items()
}

func newFolderPlan(
	h home.Home,
	snapshot LegacySnapshot,
	chats []legacyChatRecord,
) (
	plan folderPlan,
	err error,
) {
	extension, err := domain.NewExtensionID(gitExtension)
	if err != nil {
		return folderPlan{}, fmt.Errorf("migration: folders: owner: %w", err)
	}
	plan = folderPlan{
		home:      h,
		snapshot:  snapshot,
		owner:     folder.ExtensionOwner(extension),
		repos:     map[string]legacyRepository{},
		works:     map[string]legacyWorkspace{},
		checkouts: map[string]legacyWorkspace{},
		threads:   newFolderThreads(chats),
	}
	plan.index()
	plan.assign()
	return plan, nil
}

func (p *folderPlan) index() {
	for _, r := range p.snapshot.Home.Repos {
		p.repos[r.ID] = r
	}
	for _, w := range p.snapshot.Home.Workspaces {
		p.works[w.ID] = w
		if mergedCheckout(w) {
			p.checkouts[w.RepositoryID] = w
		}
	}
}

func (p *folderPlan) assign() {
	outside := map[string]legacyRepository{}
	roots := map[string]string{}
	for _, project := range p.snapshot.Home.Projects {
		roots[project.ID] = project.Path
		p.spaceIDs = append(p.spaceIDs, project.ID)
	}
	for _, r := range outsideRepos(p.snapshot) {
		outside[r.ID] = r
		roots[r.ID] = r.Path
		p.spaceIDs = append(p.spaceIDs, r.ID)
	}
	nodes, folders := treeIndex(p.snapshot)
	p.spaces = spaceFolders{nodes: nodes, folders: folders, outside: outside}
	owner := p.ownership()
	parents := newSpaceParents(p.snapshot.Home, nodes, map[string]legacyRepository{}, owner)
	p.placed = newFolderParents(parents, p.snapshot, nodes)
	p.states = folderStates{crowbarHome: p.home.Root(), roots: roots}
}

func treeIndex(
	snapshot LegacySnapshot,
) (
	nodes map[string]tree.Node,
	folders map[string]tree.Folder,
) {
	nodes = map[string]tree.Node{}
	folders = map[string]tree.Folder{}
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

func (p *folderPlan) ownership() (
	owner map[string]string,
) {
	owner = map[string]string{}
	for _, row := range p.spaces.selected(p.snapshot.Rows) {
		p.claim(owner, row)
	}
	for _, row := range p.snapshot.Rows {
		if p.foldered(row) && shown(row.Fate) {
			p.claim(owner, row)
		}
	}
	return owner
}

func (p *folderPlan) claim(
	owner map[string]string,
	row LegacyRow,
) {
	if space := p.spaces.spaceOf(row.ID, row.ProjectID); slices.Contains(p.spaceIDs, space) {
		owner[row.ID] = space
	}
}

func (p folderPlan) foldered(
	row LegacyRow,
) (
	carried bool,
) {
	if slices.Contains(repoClasses(), row.Class) {
		return true
	}
	w := p.works[row.ID]
	return slices.Contains(workspaceClasses(), row.Class) && w.Kind != legacyKindHome && !mergedCheckout(w)
}

func repoClasses() (
	classes []LegacyClass,
) {
	return []LegacyClass{ClassRepo, ClassRepoInUserFolder, ClassRepoOutsidePath, ClassDeletingRepo}
}

func workspaceClasses() (
	classes []LegacyClass,
) {
	return []LegacyClass{ClassProvisioned, ClassHeldPlaceholder, ClassUnheldPlaceholder, ClassWorkspaceUnderChat}
}

func mergedCheckout(
	w legacyWorkspace,
) (
	merged bool,
) {
	return w.Kind != legacyKindHome &&
		w.Status != legacyStatusDeleted &&
		w.IsDefault &&
		w.Provisioning == legacyShared
}

func (p folderPlan) items() (
	items []folderItem,
	err error,
) {
	userPlan, err := planUserFolders(p.snapshot, p.spaces.outside, p.spaceIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range p.snapshot.Rows {
		if !p.foldered(row) {
			continue
		}
		item, err := p.itemOf(row)
		if err != nil {
			return nil, err
		}
		item.counts = withRehung(item.counts, row)
		items = append(items, item)
	}
	for _, b := range userPlan.beneath {
		items = append(items, userFolderItem(b))
	}
	return orderedOwnedItems(items), nil
}

func (p folderPlan) itemOf(
	row LegacyRow,
) (
	item folderItem,
	err error,
) {
	space := p.spaces.spaceOf(row.ID, row.ProjectID)
	if !shown(row.Fate) || !slices.Contains(p.spaceIDs, space) {
		return skippedOwnedItem(row.ID), nil
	}
	if _, isRepo := p.repos[row.ID]; isRepo {
		return p.repoItem(row, space)
	}
	return p.workspaceItem(row, space)
}

func (p folderPlan) repoItem(
	row LegacyRow,
	space string,
) (
	item folderItem,
	err error,
) {
	r := p.repos[row.ID]
	image, err := repoImage(p.home, r)
	if err != nil {
		return folderItem{}, err
	}
	f, err := folder.New(r.ID, space, p.owner, repoOwnerKey(r.Path))
	if err != nil {
		return folderItem{}, fmt.Errorf("migration: folders: repo %s: %w", r.ID, err)
	}
	f.Parent, f.Order = p.placed.of(r.ID, space)
	f.Path = r.Path
	f.Style = repoStyle(r)
	owner, mint := p.repoThreads(r)
	item = p.ownedItem(f, owner, mint)
	item.icon = image
	item.counts = countsOf(item, countRepoFolders)
	return item, nil
}

func (p folderPlan) repoThreads(
	r legacyRepository,
) (
	owner domain.ThreadID,
	mint domain.ThreadID,
) {
	checkout, found := p.checkouts[r.ID]
	if !found {
		return "", ""
	}
	return p.threads.of(checkout)
}

func (p folderPlan) workspaceItem(
	row LegacyRow,
	space string,
) (
	item folderItem,
	err error,
) {
	w := p.works[row.ID]
	r, known := p.repos[w.RepositoryID]
	if !known {
		return skippedOwnedItem(row.ID), nil
	}
	f, err := folder.New(w.ID, space, p.owner, workspaceOwnerKey(r.Path, w))
	if err != nil {
		return folderItem{}, fmt.Errorf("migration: folders: workspace %s: %w", w.ID, err)
	}
	f.Parent, f.Order = p.placement(row, space)
	f.Style = worktreeStyle(w)
	f.State, f.Detached = p.states.of(w, space)
	owner, mint := p.threads.of(w)
	item = p.ownedItem(f, owner, mint)
	item.flattened = row.Class == ClassWorkspaceUnderChat
	if hasOwnPath(w) {
		item.folder.Path = w.CheckoutPath
		item.allocation = w.CheckoutPath
	}
	item.counts = countsOf(item, workspaceFolderCount(item))
	return item, nil
}

func (p folderPlan) placement(
	row LegacyRow,
	space string,
) (
	parent string,
	order int,
) {
	if row.Class == ClassWorkspaceUnderChat {
		return p.placed.flattened(row.ID, space)
	}
	return p.placed.of(row.ID, space)
}

func (p folderPlan) ownedItem(
	f folder.Folder,
	owner domain.ThreadID,
	mint domain.ThreadID,
) (
	item folderItem,
) {
	return folderItem{key: ownedKeyPrefix + f.ID, folder: folder.Restore(f, p.owner, owner), mint: mint}
}

func workspaceFolderCount(
	item folderItem,
) (
	kind string,
) {
	if item.allocation != "" {
		return countPathFolders
	}
	return countPlaceholderFolders
}

func countsOf(
	item folderItem,
	kind string,
) (
	counts migrate.Counts,
) {
	counts = migrate.Counts{kind: 1}
	flags := map[string]bool{
		countMintedThreads:   item.mint != "",
		countAllocations:     item.allocation != "",
		countDetachedFolders: item.folder.Detached,
		countFlattened:       item.flattened,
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
	item folderItem,
) {
	return folderItem{key: skippedKeyPrefix + id, counts: migrate.Counts{countSkipped: 1}}
}

func orderedOwnedItems(
	items []folderItem,
) (
	ordered []folderItem,
) {
	byID := map[string]folder.Folder{}
	for _, item := range items {
		if item.folder.ID != "" {
			byID[item.folder.ID] = item.folder
		}
	}
	depth := map[string]int{}
	for id := range byID {
		depth[id] = depthOf(id, byID)
	}
	ordered = slices.Clone(items)
	slices.SortStableFunc(ordered, func(
		a folderItem,
		b folderItem,
	) int {
		return cmp.Or(
			cmp.Compare(depth[a.folder.ID], depth[b.folder.ID]),
			cmp.Compare(a.folder.Order, b.folder.Order),
			cmp.Compare(a.key, b.key),
		)
	})
	return ordered
}

func userFolderItem(
	b spaceFolder,
) (
	item folderItem,
) {
	placed := folderItemOf(b)
	return folderItem{key: placed.key, counts: placed.counts, folder: b.folder}
}
