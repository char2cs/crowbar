package storm

import (
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

const (
	tablesGlob    = "v1/*.yaml"
	testHookRoute = "/testhooks/"
)

func MutatingRoutes(
	fsys fs.FS,
) (
	routes []Route,
	err error,
) {
	return routesOf(fsys, keyed)
}

func ReplacingRoutes(
	fsys fs.FS,
) (
	routes []Route,
	err error,
) {
	return routesOf(fsys, replacing)
}

func routesOf(
	fsys fs.FS,
	accept func(method string) bool,
) (
	routes []Route,
	err error,
) {
	files, err := fs.Glob(fsys, tablesGlob)
	if err != nil {
		return nil, fmt.Errorf("mutating routes: %w", err)
	}
	for _, file := range files {
		found, readErr := tableRoutes(fsys, file, accept)
		if readErr != nil {
			return nil, readErr
		}
		routes = append(routes, found...)
	}
	slices.SortFunc(routes, byAction)
	return routes, nil
}

func tableRoutes(
	fsys fs.FS,
	file string,
	accept func(method string) bool,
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
		if accept(route.Method) && !strings.HasPrefix(route.Path, testHookRoute) {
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

func replacing(
	method string,
) bool {
	return method == http.MethodPut
}

func byAction(
	a Route,
	b Route,
) int {
	return strings.Compare(a.Action, b.Action)
}
