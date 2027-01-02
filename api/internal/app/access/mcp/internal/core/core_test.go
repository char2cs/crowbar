package core_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/chat"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/usage"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/port"
	repofolder "github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	foldertree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const spaceID = "space-1"

type coreTitles struct {
	renamed []string
	err     error
}

func (c *coreTitles) Rename(
	_ context.Context,
	id string,
	title string,
	source string,
) error {
	c.renamed = append(c.renamed, id+"|"+title+"|"+source)
	return c.err
}

type coreThreads struct {
	threads []chat.Thread
	err     error
}

func (c coreThreads) List(
	_ context.Context,
	_ string,
) (
	[]chat.Thread,
	error,
) {
	return c.threads, c.err
}

type coreLogs struct {
	turns []chat.Turn
	read  []string
	err   error
}

func (c *coreLogs) ReadChatLog(
	_ context.Context,
	threadID string,
) (
	[]chat.Turn,
	error,
) {
	c.read = append(c.read, threadID)
	return c.turns, c.err
}

type coreFolders struct {
	tree foldertree.Tree
	err  error
}

func (c coreFolders) Tree(
	_ context.Context,
	_ string,
) (
	repofolder.Snapshot,
	error,
) {
	return repofolder.Snapshot{Tree: c.tree}, c.err
}

type coreRig struct {
	core    port.Core
	titles  *coreTitles
	logs    *coreLogs
	metrics *usage.Metrics
	caller  caller.Caller
}

func newCoreRig(
	threads []chat.Thread,
) (
	r *coreRig,
) {
	root := folder.Restore(folder.Folder{ID: "root", Space: spaceID}, folder.UserOwner(), "")
	mine := folder.Restore(folder.Folder{ID: "mine", Space: spaceID, Parent: "root"}, folder.UserOwner(), "")
	below := folder.Restore(folder.Folder{ID: "below", Space: spaceID, Parent: "mine", Style: style.Style{Label: "Backend"}}, folder.UserOwner(), "")
	aside := folder.Restore(folder.Folder{ID: "aside", Space: spaceID, Parent: "root"}, folder.UserOwner(), "")
	tree := foldertree.Load(spaceID, []folder.Folder{root, mine, below, aside}, map[domainthread.ID]folder.Placement{
		"self":    {Folder: "mine", ParentThread: "above"},
		"above":   {Folder: "mine"},
		"thread":  {Folder: "mine", ParentThread: "self"},
		"deep":    {Folder: "below", ParentThread: "thread"},
		"sibling": {Folder: "mine", ParentThread: "above"},
		"other":   {Folder: "below"},
		"outside": {Folder: "aside"},
	})
	r = &coreRig{
		titles:  &coreTitles{},
		logs:    &coreLogs{},
		metrics: usage.New(),
		caller: caller.Caller{
			ThreadID:   "self",
			SpaceID:    spaceID,
			ProviderID: "claude",
			Folder:     mine,
		},
	}
	r.core = core.New(r.titles, coreThreads{threads: threads}, r.logs, coreFolders{tree: tree}, r.metrics)
	return r
}

func newWorktreeRig(
	self string,
) *coreRig {
	branch := folder.Restore(folder.Folder{ID: "branch", Space: spaceID}, folder.ExtensionOwner("git"), "")
	wt := folder.Restore(folder.Folder{ID: "wt", Space: spaceID, Parent: "branch"}, folder.ExtensionOwner("git"), "git")
	tree := foldertree.Load(spaceID, []folder.Folder{branch, wt}, map[domainthread.ID]folder.Placement{
		"grandparent": {Folder: "branch"},
		"parent":      {Folder: "branch", ParentThread: "grandparent"},
		"beside":      {Folder: "branch"},
		"git":         {Folder: "wt", ParentThread: "parent"},
	})
	r := newCoreRig(nil)
	at, _ := tree.Placement(domainthread.ID(self))
	r.caller.ThreadID = self
	r.caller.Folder, _ = tree.Folder(at.Folder)
	threads := coreThreads{threads: []chat.Thread{
		{ID: "grandparent", Title: "Goal"}, {ID: "parent", Title: "Plan"}, {ID: "beside", Title: "Else"}, {ID: "git", Title: "Build"},
	}}
	r.core = core.New(r.titles, threads, r.logs, coreFolders{tree: tree}, r.metrics)
	return r
}

func turns(
	n int,
) (
	out []chat.Turn,
) {
	for i := 1; i <= n; i++ {
		out = append(out, chat.Turn{Speaker: "user", Body: fmt.Sprintf("turn-%d", i)})
	}
	return out
}

func (r *coreRig) call(
	name string,
	args string,
) (
	string,
	error,
) {
	text, _, err := r.core.Call(context.Background(), r.caller, name, json.RawMessage(args))
	return text, err
}

func TestCore_UnknownToolIsCountedAsUnknown(t *testing.T) {
	r := newCoreRig(nil)

	_, err := r.call("nope", `{}`)

	require.ErrorContains(t, err, `unknown tool "nope"`)
	require.Equal(t, map[string]usage.ToolStat{core.UnknownToolMetric: {Calls: 1, Failures: 1}}, r.metrics.Snapshot())
}

func TestCore_CountsCallsAndFailuresPerTool(t *testing.T) {
	r := newCoreRig(nil)
	r.titles.err = errors.New("store down")

	_, first := r.call("set_chat_title", `{"title":"A"}`)
	r.titles.err = nil
	_, second := r.call("set_chat_title", `{"title":"B"}`)
	_, third := r.call("list_folders", ``)

	require.Error(t, first)
	require.NoError(t, second)
	require.NoError(t, third)
	require.Equal(t, map[string]usage.ToolStat{
		"set_chat_title": {Calls: 2, Failures: 1},
		"list_folders":   {Calls: 1},
	}, r.metrics.Snapshot())
}

func TestCore_RefusesArgumentsThatAreNotJSON(t *testing.T) {
	r := newCoreRig(nil)

	_, err := r.call("get_chat_log", `[1]`)

	require.ErrorContains(t, err, "arguments are not valid for this tool")
	require.Equal(t, usage.ToolStat{Calls: 1, Failures: 1}, r.metrics.Snapshot()["get_chat_log"])
}
