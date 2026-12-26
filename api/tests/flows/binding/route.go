package binding

import (
	"fmt"
	"net/url"
)

type Route struct {
	Method string            `yaml:"method"`
	Path   string            `yaml:"path"`
	Fields map[string]string `yaml:"fields"`
	Query  []string          `yaml:"query"`
	Raw    string            `yaml:"raw"`
}

func (r Route) wireName(
	arg string,
) string {
	if renamed, found := r.Fields[arg]; found {
		return renamed
	}
	return arg
}

func (r Route) takeQuery(
	rest map[string]any,
) (
	values url.Values,
) {
	values = url.Values{}
	for _, arg := range r.Query {
		value, found := rest[arg]
		if !found {
			continue
		}
		values.Set(r.wireName(arg), fmt.Sprint(value))
		delete(rest, arg)
	}
	return values
}

func (r Route) takeRaw(
	rest map[string]any,
) (
	body []byte,
) {
	value, found := rest[r.Raw]
	if r.Raw == "" || !found {
		return nil
	}
	delete(rest, r.Raw)
	return fmt.Append(nil, value)
}
