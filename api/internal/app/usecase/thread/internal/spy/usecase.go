package spy

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func NewUsecase(
	fake *Agent,
	files *Files,
) thread.Usecase {
	return thread.New(thread.Ports{
		Creator:       fake,
		Submitter:     fake,
		Retrier:       fake,
		Mover:         fake,
		Deleter:       fake,
		Registry:      fake,
		Settings:      fake,
		SurfaceSetter: fake,
		MoveCanceller: fake,
		Prompter:      fake,
		Answerer:      fake,
		Stopper:       fake,
		Resumer:       fake,
		Storage:       files,
		Chunker:       files,
		Snapshots:     fake,
		Pages:         fake,
		Evidence:      fake,
		Surface:       fake,
	})
}
