package main

//go:generate make bindings

import (
	"fmt"
	"os"
	"time"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	witmigration "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/migration"
	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	witspaces "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/spaces"
	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	witthreads "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/threads"
	wallclock "github.com/char2cs/crowbar/extensions/git/internal/bindings/wasi/clocks/wall-clock"
	wasirandom "github.com/char2cs/crowbar/extensions/git/internal/bindings/wasi/random/random"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/export"
	"github.com/char2cs/crowbar/extensions/git/internal/host/call"
	"github.com/char2cs/crowbar/extensions/git/internal/host/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	hostdecoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/event"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
	"github.com/char2cs/crowbar/extensions/git/internal/host/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/net"
	"github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
	"github.com/char2cs/crowbar/extensions/git/internal/host/random"
	"github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
	hoststorage "github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

var _ = export.Bind(guest.NewRouter(routes()))

func routes() guest.Routes {
	built, err := app.Build(realImports())
	if err != nil {
		fmt.Fprintln(os.Stderr, "git: build routes:", err)
		os.Exit(1)
	}
	return built
}

func main() {}

func realImports() port.Imports {
	return port.Imports{
		Call:       callImports(),
		Clock:      clockImports(),
		Constraint: constraintImports(),
		Decoration: decorationImports(),
		Event:      eventImports(),
		Folder:     folderImports(),
		Fs:         fsImports(),
		Log:        logImports(),
		Migration:  migrationImports(),
		Net:        netImports(),
		Operation:  operationImports(),
		Process:    processImports(),
		Random:     randomImports(),
		Setting:    settingImports(),
		Space:      spaceImports(),
		Storage:    storageImports(),
		Thread:     threadImports(),
	}
}

func callImports() call.Imports {
	return call.Imports{
		Pending:  witcalls.Pending,
		Complete: witcalls.Complete,
		List:     witcalls.List,
	}
}

func constraintImports() constraint.Imports {
	return constraint.Imports{
		Set:   witconstraints.Set,
		Clear: witconstraints.Clear,
	}
}

func decorationImports() hostdecoration.Imports {
	return hostdecoration.Imports{
		Get:   witdecorations.Get,
		Set:   witdecorations.Set,
		Clear: witdecorations.Clear,
	}
}

func eventImports() event.Imports {
	return event.Imports{
		Emit: witevents.Emit,
	}
}

func folderImports() folder.Imports {
	return folder.Imports{
		Upsert:            witfolders.Upsert,
		Remove:            witfolders.Remove,
		List:              witfolders.List,
		AllocatePath:      witfolders.AllocatePath,
		PutIcon:           witfolders.PutIcon,
		SetIgnorePatterns: witfolders.SetIgnorePatterns,
	}
}

func fsImports() fs.Imports {
	return fs.Imports{
		Read:   witfs.Read,
		List:   witfs.List,
		Stat:   witfs.Stat,
		Remove: witfs.Remove,
	}
}

func logImports() log.Imports {
	return log.Imports{
		Write:  witlog.Write,
		Status: witlog.Status,
	}
}

func migrationImports() migration.Imports {
	return migration.Imports{
		Handoff: witmigration.Handoff,
	}
}

func settingImports() setting.Imports {
	return setting.Imports{
		Get: witsettings.Get,
	}
}

func spaceImports() space.Imports {
	return space.Imports{
		Get:  witspaces.Get,
		List: witspaces.List,
	}
}

func storageImports() hoststorage.Imports {
	return hoststorage.Imports{
		Get:    witstorage.Get,
		Set:    witstorage.Set,
		Delete: witstorage.Delete,
		List:   witstorage.List,
	}
}

func threadImports() thread.Imports {
	return thread.Imports{
		Create: witthreads.Create,
		List:   witthreads.List,
		Move:   witthreads.Move,
		Get:    witthreads.Get,
		Post:   witthreads.Post,
		Delete: witthreads.Delete,
	}
}

func clockImports() clock.Imports {
	return clock.Imports{
		Now:   wallclock.Now,
		Sleep: time.Sleep,
	}
}

func randomImports() random.Imports {
	return random.Imports{Bytes: wasirandom.GetRandomBytes}
}

func netImports() net.Imports {
	return net.Imports{Fetch: fetch}
}

func fetch(req witnet.Request) (
	response witnet.Response,
	failure *witnet.Error,
) {
	result := witnet.Fetch(req)
	if failure = result.Err(); failure != nil {
		return witnet.Response{}, failure
	}
	return *result.OK(), nil
}

func operationImports() operation.Imports {
	return operation.Imports{
		Start:     witoperations.Start,
		ID:        witoperations.Operation.ID,
		SaveState: witoperations.Operation.SaveState,
		Progress:  witoperations.Operation.Progress,
		Cancelled: witoperations.Operation.Cancelled,
		Finish:    witoperations.Operation.Finish,
		Drop:      witoperations.Operation.ResourceDrop,
	}
}

func processImports() process.Imports {
	return process.Imports{
		Run:  run,
		Read: read,
		Wait: wait,
		Kill: kill,
		Drop: drop,
	}
}

func run(cmd witprocess.Command) cm.Result[witprocess.ErrorShape, uint32, witprocess.Error] {
	result := witprocess.Run(cmd)
	if failure := result.Err(); failure != nil {
		return cm.Err[cm.Result[witprocess.ErrorShape, uint32, witprocess.Error]](*failure)
	}
	return cm.OK[cm.Result[witprocess.ErrorShape, uint32, witprocess.Error]](uint32(*result.OK()))
}

func read(handle uint32) cm.Result[witprocess.ErrorShape, cm.Option[witprocess.Chunk], witprocess.Error] {
	return witprocess.Child(handle).Read()
}

func wait(handle uint32) cm.Result[witprocess.ErrorShape, int32, witprocess.Error] {
	return witprocess.Child(handle).Wait()
}

func kill(handle uint32) {
	witprocess.Child(handle).Kill()
}

func drop(handle uint32) {
	witprocess.Child(handle).ResourceDrop()
}
