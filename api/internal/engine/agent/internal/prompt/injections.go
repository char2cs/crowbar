package prompt

import (
	"strings"
	"sync"
)

const mergedSeparator = "\n\n"

type Injections struct {
	mu       sync.Mutex
	injected map[string][]string
}

func NewInjections() *Injections {
	return &Injections{injected: map[string][]string{}}
}

func (i *Injections) RecordInjection(
	runnerID string,
	docs ...string,
) {
	i.mu.Lock()
	defer i.mu.Unlock()
	for _, doc := range docs {
		if doc != "" {
			i.injected[runnerID] = append(i.injected[runnerID], doc)
		}
	}
}

func (i *Injections) ConsumeInjectedPrefix(
	runnerID string,
	text string,
) (
	remainder string,
	found bool,
) {
	if text == "" {
		return text, false
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	docs := i.injected[runnerID]
	for index, doc := range docs {
		at := strings.Index(text, doc)
		if at < 0 {
			continue
		}
		i.injected[runnerID] = append(docs[:index:index], docs[index+1:]...)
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

func (i *Injections) ForgetRunner(
	runnerID string,
) {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.injected, runnerID)
}
