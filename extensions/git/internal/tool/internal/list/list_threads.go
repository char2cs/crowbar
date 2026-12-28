package list

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/render"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/thread"
)

const (
	listFailed = "agenttools: list_review_threads: %w"
	oneThread  = "Showing thread %s in full: %d messages.\n"
	noThread   = "no review thread "
)

func (s *List) Handle(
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
	threads, err := s.readerFor(in).List(invoke.OwnerOf(call))
	if err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(listFailed, err)
	}
	if in.ThreadID != "" {
		return singleThread(threads, in.ThreadID)
	}
	if !in.IncludeResolved {
		threads = slices.DeleteFunc(slices.Clone(threads), func(item thread.Thread) bool {
			return item.IsResolved
		})
	}
	return invoke.Done(pageOfThreads(threads, in)), nil
}

func pageOfThreads(
	threads []thread.Thread,
	in listArgs,
) string {
	page := invoke.ForwardWindow(len(threads), in.Offset, invoke.PageSize(in.Limit, invoke.DefaultThreadPage, invoke.MaxThreadPage))
	note := invoke.ForwardNote("threads", invoke.NameList, page)
	if page.Total == 0 {
		return render.Threads(nil)
	}
	if page.Empty() {
		return note
	}
	return note + render.Threads(threads[page.Start:page.End])
}

func singleThread(
	threads []thread.Thread,
	id string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	index := slices.IndexFunc(threads, func(item thread.Thread) bool {
		return item.ID == id
	})
	if index < 0 {
		return answer.ToolOutcome{}, problem.Error{Kind: problem.KindNotFound, Message: noThread + id}
	}
	item := threads[index]
	return invoke.Done(fmt.Sprintf(oneThread, item.ID, len(item.Messages)) + render.Thread(item)), nil
}

func (s *List) readerFor(in listArgs) port.ThreadReader {
	asksForResolved := in.IncludeResolved || in.ThreadID != ""
	if asksForResolved {
		return s.deps.History
	}
	return s.deps.Reader
}
