package api

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
)

func checkHTTP(d *spec.Descriptor) error {
	apiSpec := d.Runtime.API
	if err := checkEndpoint(d, api.FormatSSE); err != nil {
		return err
	}
	if len(apiSpec.Requests) == 0 || apiSpec.Stream.Path == "" {
		return text.Invalid(d.ID, "runtime.api delivery http requires requests and stream.path")
	}
	if err := checkAuth(d); err != nil {
		return err
	}
	captured := capturedNames(d)
	replies := replyRequests(d)
	for name, r := range apiSpec.Requests {
		if err := checkRequestShape(d, name, r); err != nil {
			return err
		}
		if _, replied := replies[name]; replied {
			continue
		}
		if err := checkRequestPlaceholders(d, name, r, captured); err != nil {
			return err
		}
	}
	if err := checkPlaceholders(d, "stream.path", apiSpec.Stream.Path, captured); err != nil {
		return err
	}
	return checkRequestRefs(d)
}

func capturedNames(d *spec.Descriptor) (captured map[string]struct{}) {
	captured = map[string]struct{}{}
	for _, r := range d.Runtime.API.Requests {
		for name := range r.Capture {
			captured[name] = struct{}{}
		}
	}
	for _, e := range d.Events {
		for _, steps := range [][]payload.CallStep{e.Fresh, e.Resume, e.Action} {
			markSent(captured, steps)
		}
	}
	return captured
}

func markSent(
	captured map[string]struct{},
	steps []payload.CallStep,
) {
	for _, s := range steps {
		for name := range s.Send {
			captured[name] = struct{}{}
		}
	}
}

func replyRequests(d *spec.Descriptor) (replies map[string]struct{}) {
	replies = map[string]struct{}{}
	for _, e := range d.Events {
		replies[e.ReplyRequest] = struct{}{}
	}
	return replies
}
