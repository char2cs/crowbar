package main

import (
	"context"
	"errors"
	"maps"
	"slices"
)

type Hooks map[string][]Registration

func (h Hooks) Fire(
	ctx context.Context,
	event string,
	target string,
	body []byte,
) (
	answer string,
	err error,
) {
	for _, registration := range h[event] {
		if !registration.Applies(target) {
			continue
		}
		reply, runErr := registration.Hook.Run(ctx, body)
		err = errors.Join(err, runErr)
		answer = reply
	}
	return answer, err
}

func (h Hooks) FireRoute(
	ctx context.Context,
	route string,
	body []byte,
) (
	answer string,
	err error,
) {
	for _, hook := range h.routed(route) {
		reply, runErr := hook.Run(ctx, body)
		err = errors.Join(err, runErr)
		answer = reply
	}
	return answer, err
}

func (h Hooks) routed(
	route string,
) (
	hooks []Hook,
) {
	for _, event := range slices.Sorted(maps.Keys(h)) {
		hooks = append(hooks, routedIn(h[event], route)...)
	}
	return hooks
}

func routedIn(
	registrations []Registration,
	route string,
) (
	hooks []Hook,
) {
	for _, registration := range registrations {
		if registration.Hook.Route() == route {
			hooks = append(hooks, registration.Hook)
		}
	}
	return hooks
}
