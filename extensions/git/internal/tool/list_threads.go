package tool

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	listFailed = "agenttools: list_review_threads: %w"
	oneThread  = "Showing thread %s in full: %d messages.\n"
	noThread   = "no review thread "
)

func (s *Service) listThreads(
	call guest.Call,
	raw string,
) (
	outcome guest.ToolOutcome,
	err error,
) {
	in, err := decode[listArgs](raw)
	if err != nil {
		return guest.ToolOutcome{}, err
	}
	threads, err := s.deps.Reader.List(ownerOf(call))
	if err != nil {
		return guest.ToolOutcome{}, fmt.Errorf(listFailed, err)
	}
	if in.ThreadID != "" {
		return singleThread(threads, in.ThreadID)
	}
	if !in.IncludeResolved {
		threads = slices.DeleteFunc(slices.Clone(threads), func(thread Thread) bool {
			return thread.IsResolved
		})
	}
	return done(pageOfThreads(threads, in)), nil
}

func pageOfThreads(
	threads []Thread,
	in listArgs,
) string {
	page := forwardWindow(len(threads), in.Offset, in.Limit, defaultThreadPage, maxThreadPage)
	note := forwardNote("threads", NameList, page)
	if page.total == 0 {
		return renderThreads(nil)
	}
	if page.empty() {
		return note
	}
	return note + renderThreads(threads[page.start:page.end])
}

func singleThread(
	threads []Thread,
	id string,
) (
	outcome guest.ToolOutcome,
	err error,
) {
	index := slices.IndexFunc(threads, func(thread Thread) bool {
		return thread.ID == id
	})
	if index < 0 {
		return guest.ToolOutcome{}, guest.Error{Kind: guest.KindNotFound, Message: noThread + id}
	}
	thread := threads[index]
	return done(fmt.Sprintf(oneThread, thread.ID, len(thread.Messages)) + renderThread(thread)), nil
}
