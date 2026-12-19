package port

import (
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

type Imports struct {
	Call       call.Imports
	Clock      clock.Imports
	Constraint constraint.Imports
	Decoration hostdecoration.Imports
	Event      event.Imports
	Folder     folder.Imports
	Fs         fs.Imports
	Log        log.Imports
	Migration  migration.Imports
	Net        net.Imports
	Operation  operation.Imports
	Process    process.Imports
	Random     random.Imports
	Setting    setting.Imports
	Space      space.Imports
	Storage    hoststorage.Imports
	Thread     thread.Imports
}
