package hooklistener

import (
	"net/http"
	"regexp"
)

const (
	hookRoutePattern = `^/v1/spaces/[^/]+/runners/[^/]+/hooks/[^/]+/[^/]+$`
	mcpRoutePattern  = `^/v1/runners/[^/]+/mcp/[^/]+$`
)

func Gate(
	next http.Handler,
) http.Handler {
	hookRoute := regexp.MustCompile(hookRoutePattern)
	mcpRoute := regexp.MustCompile(mcpRoutePattern)
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		isHook := r.Method == http.MethodPost && hookRoute.MatchString(r.URL.Path)
		isMCP := (r.Method == http.MethodPost || r.Method == http.MethodGet) && mcpRoute.MatchString(r.URL.Path)
		if !isHook && !isMCP {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
