package planner

import (
	"errors"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

const (
	Space = "space-1"
	Repo  = "repo"
	root  = "/repo"
)

var ErrFault = errors.New("fault")

type World struct {
	Listed   []row.Folder
	Known    map[string]chat.Thread
	Answers  map[string]pr.Answer
	Surveyed pr.Survey
	Kept     map[string]pr.Record
	Stored   []string
	Badges   []string
	Unlocked bool
	Failures map[string]error
	Did      []string
	Logged   []string
}

func New(listed ...row.Folder) *World {
	return &World{
		Listed:   append([]row.Folder{{ID: "id-" + Repo, Key: Repo, Kind: row.KindRepo, Root: root, Path: root, Branch: "main"}}, listed...),
		Known:    map[string]chat.Thread{},
		Answers:  map[string]pr.Answer{},
		Kept:     map[string]pr.Record{},
		Failures: map[string]error{},
	}
}

func Worktree(
	key string,
	parent string,
) row.Folder {
	return row.Folder{
		ID:     "id-" + key,
		Key:    key,
		Parent: parent,
		Kind:   row.KindWorktree,
		Root:   root,
		Path:   "/wt/" + key,
		Branch: key,
	}
}

func Open(
	branch string,
	base string,
) pr.Answer {
	return pr.Answer{Answered: true, Pull: &pr.PullRequest{Head: branch, Base: base, Status: "open"}}
}

func (w *World) Deps() port.Deps {
	return port.Deps{
		Folders:     w,
		Threads:     w,
		Forge:       w,
		Pulls:       kept{w},
		Git:         w,
		Decorations: w,
		Marked:      w,
		Protector:   w,
		Storage:     stored{w},
		Errands:     w,
		Logger:      w,
	}
}

func (w *World) did(
	name string,
	words ...string,
) error {
	w.Did = append(w.Did, strings.Join(append([]string{name}, words...), " "))
	return w.Failures[name]
}

func (w *World) Outline(string) (
	folders []row.Folder,
	err error,
) {
	for _, folder := range w.Listed {
		folder.Branch = ""
		folders = append(folders, folder)
	}
	return folders, w.Failures["outline"]
}

func (w *World) Near(
	_ string,
	key string,
) (
	folders []row.Folder,
	err error,
) {
	target, _ := row.ByKey(w.Listed, key)
	for _, folder := range w.Listed {
		if folder.Root == target.Root {
			folders = append(folders, folder)
		}
	}
	return folders, w.Failures["near"]
}

func (w *World) Reparent(
	_ string,
	key string,
	parent string,
) error {
	return w.did("reparent", key, parent)
}

func (w *World) Get(id string) (
	thread chat.Thread,
	err error,
) {
	return w.Known[id], w.Failures["thread"]
}

func (w *World) PollOnView(
	_ string,
	branch string,
) (
	answer pr.Answer,
	err error,
) {
	return w.Answers[branch], w.did("poll", branch)
}

func (w *World) Survey(cwd string) (
	survey pr.Survey,
	err error,
) {
	return w.Surveyed, w.did("survey", cwd)
}

func (w *World) Fetch(
	_ string,
	branch string,
) error {
	return w.did("fetch", branch)
}

func (w *World) FastForward(
	_ string,
	ref string,
) error {
	return w.did("forward", ref)
}

func (w *World) Clear(
	target row.Target,
	surface string,
) error {
	return w.did("clear", string(target.Kind), target.ID+target.Path, surface)
}

func (w *World) Badged(string) (
	paths []string,
	err error,
) {
	return w.Badges, w.Failures["badged"]
}

func (w *World) Record(
	folder string,
	paths []string,
) error {
	return w.did("badge", append([]string{folder}, paths...)...)
}

func (w *World) Protect(
	_ string,
	folder row.Folder,
) (
	locked bool,
	err error,
) {
	return !w.Unlocked, w.did("protect", folder.Key)
}

func (w *World) Spread(
	name string,
	_ string,
	folders []string,
) error {
	if len(folders) == 0 {
		return nil
	}
	return w.did("spread", name, strings.Join(folders, ","))
}

func (w *World) Debug(message string) {
	w.Logged = append(w.Logged, "debug "+message)
}

func (w *World) Warn(message string) {
	w.Logged = append(w.Logged, "warn "+message)
}
