package pair

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	maxLimitedSources  = 4096
	msgTooManyRequests = "too many requests, try again shortly"
)

type sourceLimiter struct {
	limit  int
	window time.Duration
	now    func() time.Time

	mu      sync.Mutex
	sources map[string]*sourceWindow
}

func newSourceLimiter(
	limit int,
	window time.Duration,
	now func() time.Time,
) *sourceLimiter {
	return &sourceLimiter{limit: limit, window: window, now: now, sources: map[string]*sourceWindow{}}
}

func (l *sourceLimiter) handle(
	c *gin.Context,
) {
	if !l.allow(sourceOf(c.Request.RemoteAddr)) {
		response.WriteErr(c, http.StatusTooManyRequests, msgTooManyRequests)
		c.Abort()
		return
	}
	c.Next()
}

func (l *sourceLimiter) allow(
	source string,
) (
	within bool,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	w, ok := l.sources[source]
	if !ok || now.After(w.ends) {
		l.makeRoom(now)
		w = &sourceWindow{ends: now.Add(l.window)}
		l.sources[source] = w
	}
	w.count++
	return w.count <= l.limit
}

func (l *sourceLimiter) makeRoom(
	now time.Time,
) {
	if len(l.sources) < maxLimitedSources {
		return
	}
	for source, w := range l.sources {
		if now.After(w.ends) {
			delete(l.sources, source)
		}
	}
	if len(l.sources) < maxLimitedSources {
		return
	}
	l.evictOldest()
}

func (l *sourceLimiter) evictOldest() {
	var (
		oldest     string
		oldestEnds time.Time
	)
	for source, w := range l.sources {
		if oldestEnds.IsZero() || w.ends.Before(oldestEnds) {
			oldest, oldestEnds = source, w.ends
		}
	}
	delete(l.sources, oldest)
}
