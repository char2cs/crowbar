package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func checkRequestShape(
	d *spec.Descriptor,
	name string,
	r api.RequestSpec,
) error {
	if !slices.Contains([]string{"GET", "POST", "PUT", "PATCH", "DELETE"}, r.Method) {
		return text.Invalid(d.ID, "runtime.api.requests[%s].method %q is not an http method", name, r.Method)
	}
	if !strings.HasPrefix(r.Path, "/") {
		return text.Invalid(d.ID, "runtime.api.requests[%s].path must start with /", name)
	}
	for _, code := range r.OKStatus {
		if code < http.StatusOK || code > 599 {
			return text.Invalid(d.ID, "runtime.api.requests[%s].ok_status %d is not an http status", name, code)
		}
	}
	return nil
}

func checkRequestPlaceholders(
	d *spec.Descriptor,
	name string,
	r api.RequestSpec,
	captured map[string]struct{},
) error {
	if err := checkPlaceholders(d, "requests["+name+"].path", r.Path, captured); err != nil {
		return err
	}
	return checkTree(d, "requests["+name+"].body", r.Body, captured)
}

func checkTree(
	d *spec.Descriptor,
	where string,
	v any,
	captured map[string]struct{},
) error {
	switch t := v.(type) {
	case string:
		return checkPlaceholders(d, where, t, captured)
	case map[string]any:
		return checkTreeMap(d, where, t, captured)
	case []any:
		return checkTreeList(d, where, t, captured)
	}
	return nil
}

func checkTreeMap(
	d *spec.Descriptor,
	where string,
	m map[string]any,
	captured map[string]struct{},
) error {
	for k, e := range m {
		if err := checkTree(d, where+"."+k, e, captured); err != nil {
			return err
		}
	}
	return nil
}

func checkTreeList(
	d *spec.Descriptor,
	where string,
	list []any,
	captured map[string]struct{},
) error {
	for _, e := range list {
		if err := checkTree(d, where, e, captured); err != nil {
			return err
		}
	}
	return nil
}

func checkPlaceholders(
	d *spec.Descriptor,
	where string,
	s string,
	captured map[string]struct{},
) error {
	for _, m := range placeholderPattern().FindAllStringSubmatch(s, -1) {
		name := m[1]
		if isCapturedOrInput(name, captured) {
			continue
		}
		return text.Invalid(d.ID, "runtime.api.%s: {%s} is neither captured by a request nor supplied by Crowbar", where, name)
	}
	return nil
}

func isCapturedOrInput(
	name string,
	captured map[string]struct{},
) bool {
	if _, ok := captured[name]; ok {
		return true
	}
	return slices.Contains(requestInputs(), name)
}

func checkRequestRefs(d *spec.Descriptor) error {
	for name, e := range d.Events {
		if err := checkReplyRequest(d, name, e); err != nil {
			return err
		}
		if d.TransportFor(name) != string(wire.ChannelAPI) {
			continue
		}
		if err := checkEventCalls(d, name, e); err != nil {
			return err
		}
	}
	return nil
}

func checkEventCalls(
	d *spec.Descriptor,
	name string,
	e event.Spec,
) error {
	for _, steps := range [][]payload.CallStep{e.Fresh, e.Resume, e.Action} {
		if err := checkStepCalls(d, name, steps); err != nil {
			return err
		}
	}
	return nil
}

func checkReplyRequest(
	d *spec.Descriptor,
	name string,
	e event.Spec,
) error {
	if e.ReplyRequest == "" {
		return nil
	}
	if _, ok := d.Runtime.API.Requests[e.ReplyRequest]; ok {
		return nil
	}
	return text.Invalid(d.ID, "events[%s].reply_request %q is not in runtime.api.requests", name, e.ReplyRequest)
}

func checkStepCalls(
	d *spec.Descriptor,
	name string,
	steps []payload.CallStep,
) error {
	for _, s := range steps {
		if _, ok := d.Runtime.API.Requests[s.Call]; !ok {
			return text.Invalid(d.ID, "events[%s]: step call %q is not in runtime.api.requests", name, s.Call)
		}
	}
	return nil
}
