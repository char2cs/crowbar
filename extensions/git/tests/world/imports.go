package world

import (
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	witspaces "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/spaces"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/random"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	fakecall "github.com/char2cs/crowbar/extensions/git/tests/fake/call"
	fakeclock "github.com/char2cs/crowbar/extensions/git/tests/fake/clock"
	fakeconstraint "github.com/char2cs/crowbar/extensions/git/tests/fake/constraint"
	fakedecoration "github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	fakeevent "github.com/char2cs/crowbar/extensions/git/tests/fake/event"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	fakefs "github.com/char2cs/crowbar/extensions/git/tests/fake/fs"
	fakelog "github.com/char2cs/crowbar/extensions/git/tests/fake/log"
	fakemigration "github.com/char2cs/crowbar/extensions/git/tests/fake/migration"
	fakenet "github.com/char2cs/crowbar/extensions/git/tests/fake/net"
	fakeprocess "github.com/char2cs/crowbar/extensions/git/tests/fake/process"
	fakesetting "github.com/char2cs/crowbar/extensions/git/tests/fake/setting"
	fakestorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
	fakethread "github.com/char2cs/crowbar/extensions/git/tests/fake/thread"
)

func ImportsOver(
	host *fake.Host,
	repo *fake.Repo,
) port.Imports {
	spaces := []types.SpaceInfo{{ID: Space, Name: "One", Root: filepath.Dir(repo.Dir())}}
	return port.Imports{
		Call:       fakecall.Table(host.Calls),
		Clock:      fakeclock.Table(host.Clock),
		Constraint: fakeconstraint.Table(host.Constraints),
		Decoration: fakedecoration.Table(host.Decorations),
		Event:      fakeevent.Table(host.Events),
		Folder:     fakefolder.Table(host.Folders),
		Fs:         fakefs.Table(host.Fs),
		Log:        fakelog.Table(host.Log),
		Migration:  fakemigration.Table(host.Migration),
		Net:        fakenet.Table(host.Net),
		Operation:  fake.OperationTable(host),
		Process:    fakeprocess.Table(repo.Process()),
		Random:     random.Imports{Release: handover.Free, Bytes: randomBytes()},
		Setting:    fakesetting.Table(host.Settings),
		Space:      SpaceTable(spaces, types.ErrorNotFound(Space)),
		Storage:    fakestorage.Table(host.Storage),
		Thread:     fakethread.Table(host.Threads),
	}
}

func randomBytes() func(length uint64) cm.List[uint8] {
	var issued uint8
	return func(length uint64) cm.List[uint8] {
		issued++
		filled := make([]uint8, length)
		for index := range filled {
			filled[index] = issued
		}
		return cm.ToList(filled)
	}
}

func SpaceTable(
	known []types.SpaceInfo,
	failure types.Error,
) space.Imports {
	return space.Imports{
		Release: handover.Free,
		Get: func(id string) cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error] {
			index := slices.IndexFunc(known, func(info types.SpaceInfo) bool {
				return info.ID == id
			})
			if index < 0 {
				return cm.Err[cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error]](failure)
			}
			return cm.OK[cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error]](known[index])
		},
		List: func() cm.List[types.SpaceInfo] {
			return cm.ToList(known)
		},
	}
}
