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

func New(
	ports Ports,
) Usecase {
	return Usecase{
		Creation:    creation.New(ports.Creator, ports.Submitter),
		Retries:     retry.New(ports.Retrier),
		Reads:       read.New(ports.Registry, ports.Snapshots),
		Edits:       edit.New(ports.Settings),
		Surface:     surface.New(ports.SurfaceSetter),
		Structure:   structure.New(ports.Mover, ports.MoveCanceller, ports.Deleter),
		Prompts:     message.New(ports.Prompter),
		Answers:     reply.New(ports.Answerer),
		Halts:       halt.New(ports.Stopper),
		Sessions:    session.New(ports.Resumer),
		Attachments: attachment.New(ports.Storage),
		Uploads:     upload.New(ports.Chunker),
		Feeds:       feed.New(ports.Pages),
		Artifacts:   artifact.New(ports.Evidence, ports.Surface),
	}
}
