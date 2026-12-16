package storm

import (
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

const tablesGlob = "v1/*.yaml"

type Route struct {
	Action string
	Method string
	Path   string
}

func MutatingRoutes(
	fsys fs.FS,
) (
	routes []Route,
	err error,
) {
	files, err := fs.Glob(fsys, tablesGlob)
	if err != nil {
		return nil, fmt.Errorf("mutating routes: %w", err)
	}
	for _, file := range files {
		found, readErr := tableRoutes(fsys, file)
		if readErr != nil {
			return nil, readErr
		}
		routes = append(routes, found...)
	}
	slices.SortFunc(routes, func(a Route, b Route) int { return strings.Compare(a.Action, b.Action) })
	return routes, nil
}

func tableRoutes(
	fsys fs.FS,
	file string,
) (
	routes []Route,
	err error,
) {
	source, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, fmt.Errorf("mutating routes: read %s: %w", file, err)
	}
	table, err := binding.ParseTable(source)
	if err != nil {
		return nil, fmt.Errorf("mutating routes: %s: %w", file, err)
	}
	for action, route := range table {
		if keyed(route.Method) {
			routes = append(routes, Route{Action: action, Method: route.Method, Path: route.Path})
		}
	}
	return routes, nil
}

func keyed(
	method string,
) bool {
	return slices.Contains([]string{http.MethodPost, http.MethodPatch, http.MethodDelete}, method)
}
