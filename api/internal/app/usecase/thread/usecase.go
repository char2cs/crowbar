package thread

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/answer"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/attachment"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/edit"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/feed"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/halt"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/prompt"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/retry"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/session"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/surface"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/upload"
)

type Usecase struct {
	Creation    creation.Creation
	Retries     retry.Retries
	Reads       read.Reads
	Edits       edit.Edits
	Surface     surface.Surface
	Structure   structure.Structure
	Prompts     prompt.Prompts
	Answers     answer.Answers
	Halts       halt.Halts
	Sessions    session.Sessions
	Attachments attachment.Attachments
	Uploads     upload.Uploads
	Feeds       feed.Feeds
	Artifacts   artifact.Artifacts
}
