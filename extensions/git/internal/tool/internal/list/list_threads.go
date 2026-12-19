package list

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/render"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

const (
	listFailed = "agenttools: list_review_threads: %w"
	oneThread  = "Showing thread %s in full: %d messages.\n"
	noThread   = "no review thread "
)

func (s *Lister) Handle(
	call invocation.Call,
	raw string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	in, err := invoke.Decode[listArgs](raw)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	threads, err := s.deps.Reader.List(invoke.OwnerOf(call))
	if err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(listFailed, err)
	}
	if in.ThreadID != "" {
		return singleThread(threads, in.ThreadID)
	}
	if !in.IncludeResolved {
		threads = slices.DeleteFunc(slices.Clone(threads), func(thread thread.Thread) bool {
			return thread.IsResolved
		})
	}
	return invoke.Done(pageOfThreads(threads, in)), nil
}

func pageOfThreads(
	threads []thread.Thread,
	in listArgs,
) string {
	page := invoke.ForwardWindow(len(threads), in.Offset, in.Limit, invoke.DefaultThreadPage, invoke.MaxThreadPage)
	note := invoke.ForwardNote("threads", invoke.NameList, page)
	if page.Total == 0 {
		return render.RenderThreads(nil)
	}
	if page.Empty() {
		return note
	}
	return note + render.RenderThreads(threads[page.Start:page.End])
}

func singleThread(
	threads []thread.Thread,
	id string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	index := slices.IndexFunc(threads, func(thread thread.Thread) bool {
		return thread.ID == id
	})
	if index < 0 {
		return answer.ToolOutcome{}, problem.Error{Kind: problem.KindNotFound, Message: noThread + id}
	}
	thread := threads[index]
	return invoke.Done(fmt.Sprintf(oneThread, thread.ID, len(thread.Messages)) + render.RenderThread(thread)), nil
}
