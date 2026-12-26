package binding

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

var (
	ErrUnknownAction   = errors.New("binding: no route for action")
	ErrMissingArg      = errors.New("binding: path placeholder has no argument")
	ErrIncompleteRoute = errors.New("binding: route needs a method and a path")
	ErrDuplicateAction = errors.New("binding: action bound twice in one version")
)

const (
	placeholderOpen  = "{"
	placeholderClose = "}"
)

type Binding struct {
	tables map[daemon.APIVersion]Table
}

func New(
	tables map[daemon.APIVersion]Table,
) *Binding {
	return &Binding{tables: tables}
}

func (b *Binding) Resolve(
	version daemon.APIVersion,
	action string,
	args map[string]any,
) (
	request Request,
	err error,
) {
	route, found := b.tables[version][action]
	if !found {
		return request, fmt.Errorf("resolve %s %q: %w", version, action, ErrUnknownAction)
	}
	path, rest, err := fillPath(route.Path, args)
	if err != nil {
		return request, fmt.Errorf("resolve %s %q: %w", version, action, err)
	}
	request = Request{Method: route.Method, Path: path}
	if err = request.attach(route, rest); err != nil {
		return Request{}, fmt.Errorf("resolve %s %q: %w", version, action, err)
	}
	return request, nil
}

func fillPath(
	template string,
	args map[string]any,
) (
	path string,
	rest map[string]any,
	err error,
) {
	rest = maps.Clone(args)
	path = template
	for {
		open := strings.Index(path, placeholderOpen)
		if open < 0 {
			return path, rest, nil
		}
		length := strings.Index(path[open:], placeholderClose)
		if length < 0 {
			return "", nil, fmt.Errorf("fill path %q: %w", template, ErrMissingArg)
		}
		name := path[open+len(placeholderOpen) : open+length]
		value, found := rest[name]
		if !found {
			return "", nil, fmt.Errorf("fill path %q: %q: %w", template, name, ErrMissingArg)
		}
		delete(rest, name)
		escaped := url.PathEscape(fmt.Sprint(value))
		path = path[:open] + escaped + path[open+length+len(placeholderClose):]
	}
}
