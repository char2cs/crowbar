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
	Body   []byte
}

func (r *Request) attach(
	route Route,
	rest map[string]any,
) error {
	if len(rest) == 0 {
		return nil
	}
	named := make(map[string]any, len(rest))
	for key, value := range rest {
		named[route.wireName(key)] = value
	}
	if r.Method == http.MethodGet || r.Method == http.MethodDelete {
		r.Query = url.Values{}
		for key, value := range named {
			r.Query.Set(key, fmt.Sprint(value))
		}
		return nil
	}
	body, err := json.Marshal(named)
	if err != nil {
		return fmt.Errorf("attach body: %w", err)
	}
	r.Body = body
	return nil
}
