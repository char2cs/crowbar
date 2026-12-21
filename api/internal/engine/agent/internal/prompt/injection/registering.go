package injection

import (
	"strings"
	"sync"
)

const mergedSeparator = "\n\n"

type registering struct {
	mu       sync.Mutex
	injected map[string][]string
}

func NewRegistry() *registering {
	return &registering{injected: map[string][]string{}}
}

func (r *registering) RecordInjection(
	runnerID string,
	docs ...string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, doc := range docs {
		if doc != "" {
			r.injected[runnerID] = append(r.injected[runnerID], doc)
		}
	}
}

func (r *registering) ConsumeInjectedPrefix(
	runnerID string,
	text string,
) (
	remainder string,
	found bool,
) {
	if text == "" {
		return text, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	docs := r.injected[runnerID]
	for index, doc := range docs {
		at := strings.Index(text, doc)
		if at < 0 {
			continue
		}
		r.injected[runnerID] = append(docs[:index:index], docs[index+1:]...)
		return afterDocument(text[at+len(doc):]), true
	}
	return text, false
}

func afterDocument(
	after string,
) string {
	separator := strings.Index(after, mergedSeparator)
	if separator < 0 {
		return ""
	}
	return strings.TrimSpace(after[separator+len(mergedSeparator):])
}

func (r *registering) ForgetRunner(
	runnerID string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.injected, runnerID)
}
