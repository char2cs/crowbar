package keeper_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/event"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/log"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/net"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/script"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/setting"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

const ActionsSurface = "row.actions"

type actions struct {
	decorations *decoration.Fake
}

func NewActions(host *decoration.Fake) action.Store {
	return actions{decorations: host}
}

func (a actions) Get(listed string) (states []action.State) {
	for _, shown := range a.decorations.Get(FolderTarget(listed), ActionsSurface) {
		for _, actionValue := range shown.Actions {
			states = append(states, action.State{ID: actionValue.ID, Enabled: actionValue.Enabled})
		}
	}
	return states
}

func (a actions) Set(
	listed string,
	items []action.State,
) error {
	var states []decoration.ActionState
	for _, item := range items {
		states = append(states, decoration.ActionState{ID: item.ID, Enabled: item.Enabled})
	}
	return a.decorations.Set(FolderTarget(listed), ActionsSurface, []decoration.Decoration{{Actions: states}})
}

const BadgesSurface = "row.badges"

type badges struct {
	decorations *decoration.Fake
}

func NewBadges(host *decoration.Fake) badge.Store {
	return badges{decorations: host}
}

func FolderTarget(id string) view.Target {
	return view.Target{Kind: view.TargetFolder, ID: id}
}

func (a badges) Set(
	listed string,
	items []badge.Badge,
) error {
	var shown []decoration.Decoration
	for _, item := range items {
		icon := item.Icon
		shown = append(shown, decoration.Decoration{Badge: &decoration.Badge{Icon: &icon, Lead: item.Lead}})
	}
	return a.decorations.Set(FolderTarget(listed), BadgesSurface, shown)
}

func (a badges) Clear(listed string) error {
	return a.decorations.Clear(FolderTarget(listed), BadgesSurface)
}

type constraints struct {
	constraints *constraint.Fake
}

func NewConstraints(host *constraint.Fake) rule.Constraints {
	return constraints{constraints: host}
}

func (a constraints) Set(
	listed string,
	rules []rule.Rule,
) error {
	var pushed []constraint.Constraint
	for _, item := range rules {
		pushed = append(pushed, hostRule(item))
	}
	err := a.constraints.Set(FolderTarget(listed), pushed)
	var failure fault.Error
	if !errors.As(err, &failure) || failure.Kind != fault.KindDeniedRefused {
		return err
	}
	return veto.ConstraintRefusedError{Reason: failure.Message}
}

func hostRule(item rule.Rule) (pushed constraint.Constraint) {
	pushed = constraint.Constraint{On: string(item.On), Effect: string(item.Effect), Reason: item.Reason}
	if item.Then != "" {
		then := item.Then
		pushed.Then = &then
	}
	return pushed
}

type storage struct {
	storage *domainstorage.Storage
}

func NewStorage(host *domainstorage.Storage) record.Store {
	return storage{storage: host}
}

func (a storage) Get(key string) (
	entry scope.Entry,
	found bool,
	err error,
) {
	stored, found, err := a.storage.Get(key)
	return scope.Entry{Value: stored.Value, Revision: stored.Revision}, found, err
}

func (a storage) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	_, err := a.storage.Set(key, value, &ifRevision)
	var failure fault.Error
	if !errors.As(err, &failure) || failure.Kind != fault.KindConflict {
		return err
	}
	return veto.ConflictError{Revision: failure.Revision}
}

type fakeRig struct {
	host    *Host
	service lock.Service
}

func (r *fakeRig) Host() *Host {
	return r.host
}

func (r *fakeRig) Service() lock.Service {
	return r.service
}

func (r *fakeRig) Badges() []decoration.Decoration {
	return r.host.Decorations.Get(FolderTarget(FolderID), BadgesSurface)
}

func (r *fakeRig) ActionIDs() (ids []string) {
	for _, shown := range r.host.Decorations.Get(FolderTarget(FolderID), ActionsSurface) {
		for _, chosen := range shown.Actions {
			ids = append(ids, chosen.ID)
		}
	}
	return ids
}

func (r *fakeRig) Rules() []constraint.Constraint {
	return r.host.Constraints.Rules(FolderTarget(FolderID))
}

func (r *fakeRig) Stored() string {
	entry, _, _ := r.host.Storage.Get("locks/" + OwnerKey)
	return string(entry.Value)
}

type Reporter interface {
	Helper()
	TempDir() string
	Fatalf(
		format string,
		args ...any,
	)
}

func RequireNoError(
	t Reporter,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func RequireEqual[T any](
	t Reporter,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

const (
	OwnerKey = "owner-1"
	FolderID = "folder-1"
)

type Rig interface {
	Wiring
	Shown
	Recorded
}

func New(t Reporter) Rig {
	t.Helper()
	host := NewHost(t.TempDir())
	service := lock.New(keeper.Deps{
		Store:       NewStorage(host.Storage),
		Badges:      NewBadges(host.Decorations),
		Actions:     NewActions(host.Decorations),
		Constraints: NewConstraints(host.Constraints),
	})
	return &fakeRig{host: host, service: service}
}

func Worktree() site.Folder {
	return site.Folder{ID: FolderID, Owner: OwnerKey, Kind: scope.KindWorktree}
}

func OfKind(kind scope.Kind) site.Folder {
	return site.Folder{ID: FolderID, Owner: OwnerKey, Kind: kind}
}

func ReparentRule() constraint.Constraint {
	then := "git.reparent"
	return constraint.Constraint{On: "move", Effect: "run", Then: &then}
}

func DenyRule() constraint.Constraint {
	return constraint.Constraint{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
}

func LockBadge() []decoration.Decoration {
	icon := "lock-fill"
	return []decoration.Decoration{{Badge: &decoration.Badge{Icon: &icon, Lead: true}}}
}

const (
	allocatedDir = "allocated"
	homeDir      = "home"
)

type Host struct {
	Clock       *clock.Clock
	Faults      *fault.Fake
	Storage     *domainstorage.Storage
	Folders     *folder.Fake
	Decorations *decoration.Fake
	Constraints *constraint.Fake
	Operations  *operation.Fake
	Threads     *thread.Fake
	Calls       *call.Fake
	Scripted    *script.Fake
	Exec        *process.Exec
	Fs          *fs.Fs
	Net         *net.Net
	Log         *log.Log
	Events      *event.Fake
	Settings    *setting.Fake
	Migration   *migration.Migration
}

func NewHost(root string) *Host {
	faults := fault.NewFaults()
	timer := clock.New(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	folders := folder.NewFolders(faults, filepath.Join(root, allocatedDir))
	return &Host{
		Clock:       timer,
		Faults:      faults,
		Storage:     domainstorage.NewStorage(faults),
		Folders:     folders,
		Decorations: decoration.NewDecorations(faults),
		Constraints: constraint.NewConstraints(faults),
		Operations:  operation.NewOperations(faults),
		Threads:     thread.NewThreads(faults, folders),
		Calls:       call.NewCalls(faults, timer),
		Scripted:    script.NewScripted(faults),
		Exec:        process.NewExec(faults, filepath.Join(root, homeDir)),
		Fs:          fs.NewFs(faults, timer),
		Net:         net.NewNet(faults),
		Log:         log.NewLog(),
		Events:      event.NewEvents(faults),
		Settings:    setting.NewSettings(),
		Migration:   migration.NewMigration(faults),
	}
}

type Recorded interface {
	Rules() []constraint.Constraint
	Stored() string
}

type Shown interface {
	Badges() []decoration.Decoration
	ActionIDs() []string
}

type Wiring interface {
	Host() *Host
	Service() lock.Service
}
