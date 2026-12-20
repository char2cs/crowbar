package thread

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/attachment"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/edit"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/feed"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/halt"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/reply"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/retry"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/session"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/surface"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/upload"
)

type Ports struct {
	Creator       creation.Creator
	Submitter     creation.Submitter
	Retrier       retry.Retrier
	Mover         structure.Mover
	Deleter       structure.Deleter
	Registry      read.Registry
	Settings      edit.Settings
	SurfaceSetter surface.SurfaceSetter
	MoveCanceller structure.MoveCanceller
	Prompter      message.Prompter
	Answerer      reply.Answerer
	Stopper       halt.Stopper
	Resumer       session.Resumer
	Storage       attachment.Storage
	Chunker       upload.Chunker
	Snapshots     read.Snapshots
	Pages         feed.Pages
	Evidence      artifact.Evidence
	Surface       artifact.TelemetrySurface
}
