package vocabulary

import (
	"slices"
	"sort"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/task"
)

func CheckRichMappings(d *spec.Descriptor) error {
	kinds := map[string]struct{}{
		"read": {}, "edit": {}, "execute": {}, "search": {}, "fetch": {}, "other": {},
		"mcp": {}, "subagent": {}, "plan": {}, "meta": {}, "ask": {},
	}
	statuses := map[string]struct{}{
		"pending": {}, "active": {}, "running": {}, "completed": {}, "ok": {},
		"failed": {}, "error": {}, "declined": {}, "interrupted": {}, "abandoned": {}, "done": {}, "removed": {},
		"cleared": {},
	}
	names := make([]string, 0, len(d.Events))
	for name := range d.Events {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := checkRichEvent(d.ID, name, d.Events[name], kinds, statuses); err != nil {
			return text.AtEvent(name, err)
		}
	}
	return nil
}

func checkRichEvent(
	id string,
	name string,
	declaredEvent event.Spec,
	kinds map[string]struct{},
	statuses map[string]struct{},
) error {
	if err := checkCanonicalMaps(id, name, declaredEvent, kinds, statuses); err != nil {
		return err
	}
	if err := checkLocations(id, name, declaredEvent.Locations); err != nil {
		return err
	}
	if err := checkDiffFiles(id, name, declaredEvent.DiffFiles); err != nil {
		return err
	}
	if err := checkRunningTasks(id, name, declaredEvent.RunningTasks); err != nil {
		return err
	}
	return checkPatch(id, name, declaredEvent.Patch)
}

func checkLocations(
	id string,
	name string,
	locations *payload.LocationsSpec,
) error {
	if locations == nil || !text.AnyBlank(locations.Items, locations.Path) {
		return nil
	}
	return text.Invalid(id, "events[%s].locations: items and path are required", name)
}

func checkRunningTasks(
	id string,
	name string,
	tasks *task.RunningTasksSpec,
) error {
	if tasks == nil {
		return nil
	}
	if tasks.Items != "" && tasks.ID != "" {
		return nil
	}
	return text.Invalid(id, "events[%s].running_tasks: items and id are required", name)
}

func checkPatch(
	id string,
	name string,
	p *payload.PatchSpec,
) error {
	if p == nil {
		return nil
	}
	if p.Unified != "" {
		return checkUnifiedPatch(id, name, p)
	}
	return checkHunkPatch(id, name, p)
}

func checkUnifiedPatch(
	id string,
	name string,
	p *payload.PatchSpec,
) error {
	if text.AllBlank(p.Items, p.OldStart, p.NewStart, p.Lines) {
		return nil
	}
	return text.Invalid(id, "events[%s].patch: unified excludes items, old_start, new_start and lines", name)
}

func checkHunkPatch(
	id string,
	name string,
	p *payload.PatchSpec,
) error {
	if !text.AnyBlank(p.Items, p.OldStart, p.NewStart, p.Lines) {
		return nil
	}
	return text.Invalid(id, "events[%s].patch: items, old_start, new_start and lines are required", name)
}

func checkDiffFiles(
	id string,
	name string,
	f *payload.DiffFilesSpec,
) error {
	if f == nil {
		return nil
	}
	if text.AnyBlank(f.Items, f.Path, f.Diff) {
		return text.Invalid(id, "events[%s].diff_files: items, path and diff are required", name)
	}
	if len(f.Whole) > 0 && f.Kind == "" {
		return text.Invalid(id, "events[%s].diff_files: whole needs kind", name)
	}
	for word, whole := range f.Whole {
		if whole != payload.DiffAdded && whole != payload.DiffDeleted {
			return text.Invalid(id, "events[%s].diff_files.whole[%s]: %q is neither %s nor %s",
				name, word, whole, payload.DiffAdded, payload.DiffDeleted)
		}
	}
	return nil
}

func checkCanonicalMaps(
	id string,
	name string,
	declaredEvent event.Spec,
	kinds map[string]struct{},
	statuses map[string]struct{},
) error {
	for _, mapped := range declaredEvent.KindMap {
		if _, ok := kinds[mapped]; !ok {
			return text.Invalid(id, "events[%s].kind_map: unknown canonical kind %q", name, mapped)
		}
	}
	for _, mapped := range declaredEvent.ShellKindMap {
		if mapped != runtimespec.ShellKindShell && mapped != runtimespec.ShellKindMonitor {
			return text.Invalid(id, "events[%s].shell_kind_map: unknown shell kind %q", name, mapped)
		}
	}
	for _, mapped := range declaredEvent.StatusMap {
		if err := checkStatus(id, name, mapped, statuses); err != nil {
			return err
		}
	}
	return nil
}

func checkStatus(
	id string,
	name string,
	mapped string,
	statuses map[string]struct{},
) error {
	if name == runtimespec.HookTurnFailed {
		return checkFailureKind(id, name, mapped)
	}
	if _, ok := statuses[mapped]; ok {
		return nil
	}
	return text.Invalid(id, "events[%s].status_map: unknown canonical status %q", name, mapped)
}

func checkFailureKind(
	id string,
	name string,
	mapped string,
) error {
	if slices.Contains([]string{runtimespec.FailureAuth, runtimespec.FailureLimit, runtimespec.FailureOverloaded}, mapped) {
		return nil
	}
	return text.Invalid(id, "events[%s].status_map: unknown failure kind %q", name, mapped)
}
