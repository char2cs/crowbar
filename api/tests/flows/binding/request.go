package binding

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type Request struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   []byte
}

func (r *Request) attach(
	route Route,
	rest map[string]any,
) error {
	query := route.takeQuery(rest)
	r.Body = route.takeRaw(rest)
	named := make(map[string]any, len(rest))
	for key, value := range rest {
		named[route.wireName(key)] = value
	}
	carriesQuery := r.Method == http.MethodGet || r.Method == http.MethodDelete || route.Raw != ""
	if carriesQuery {
		for key, value := range named {
			query.Set(key, fmt.Sprint(value))
		}
	}
	if len(query) > 0 {
		r.Query = query
	}
	if carriesQuery || len(named) == 0 {
		return nil
	}
	body, err := json.Marshal(named)
	if err != nil {
		return fmt.Errorf("attach body: %w", err)
	}
	r.Body = body
	return nil
}
