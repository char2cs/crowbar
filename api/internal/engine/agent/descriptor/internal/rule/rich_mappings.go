package rule

import (
	"slices"
	"sort"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkRichMappings(d *spec.Descriptor) error {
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
			return err
		}
	}
	return nil
}

func checkRichEvent(
	id string,
	name string,
	event spec.EventSpec,
	kinds map[string]struct{},
	statuses map[string]struct{},
) error {
	if err := checkCanonicalMaps(id, name, event, kinds, statuses); err != nil {
		return err
	}
	if err := checkLocations(id, name, event.Locations); err != nil {
		return err
	}
	if err := checkDiffFiles(id, name, event.DiffFiles); err != nil {
		return err
	}
	if err := checkRunningTasks(id, name, event.RunningTasks); err != nil {
		return err
	}
	return checkPatch(id, name, event.Patch)
}

func checkLocations(
	id string,
	name string,
	locations *spec.LocationsSpec,
) error {
	if locations == nil || !anyBlank(locations.Items, locations.Path) {
		return nil
	}
	return invalid(id, "events[%s].locations: items and path are required", name)
}

func checkRunningTasks(
	id string,
	name string,
	tasks *spec.RunningTasksSpec,
) error {
	if tasks == nil {
		return nil
	}
	if tasks.Items != "" && tasks.ID != "" {
		return nil
	}
	return invalid(id, "events[%s].running_tasks: items and id are required", name)
}

func checkPatch(
	id string,
	name string,
	p *spec.PatchSpec,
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
	p *spec.PatchSpec,
) error {
	if allBlank(p.Items, p.OldStart, p.NewStart, p.Lines) {
		return nil
	}
	return invalid(id, "events[%s].patch: unified excludes items, old_start, new_start and lines", name)
}

func checkHunkPatch(
	id string,
	name string,
	p *spec.PatchSpec,
) error {
	if !anyBlank(p.Items, p.OldStart, p.NewStart, p.Lines) {
		return nil
	}
	return invalid(id, "events[%s].patch: items, old_start, new_start and lines are required", name)
}

func checkDiffFiles(
	id string,
	name string,
	f *spec.DiffFilesSpec,
) error {
	if f == nil {
		return nil
	}
	if anyBlank(f.Items, f.Path, f.Diff) {
		return invalid(id, "events[%s].diff_files: items, path and diff are required", name)
	}
	if len(f.Whole) > 0 && f.Kind == "" {
		return invalid(id, "events[%s].diff_files: whole needs kind", name)
	}
	for word, whole := range f.Whole {
		if whole != spec.DiffAdded && whole != spec.DiffDeleted {
			return invalid(id, "events[%s].diff_files.whole[%s]: %q is neither %s nor %s",
				name, word, whole, spec.DiffAdded, spec.DiffDeleted)
		}
	}
	return nil
}

func checkCanonicalMaps(
	id string,
	name string,
	event spec.EventSpec,
	kinds map[string]struct{},
	statuses map[string]struct{},
) error {
	for _, mapped := range event.KindMap {
		if _, ok := kinds[mapped]; !ok {
			return invalid(id, "events[%s].kind_map: unknown canonical kind %q", name, mapped)
		}
	}
	for _, mapped := range event.ShellKindMap {
		if mapped != spec.ShellKindShell && mapped != spec.ShellKindMonitor {
			return invalid(id, "events[%s].shell_kind_map: unknown shell kind %q", name, mapped)
		}
	}
	for _, mapped := range event.StatusMap {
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
	if name == spec.HookTurnFailed {
		return checkFailureKind(id, name, mapped)
	}
	if _, ok := statuses[mapped]; ok {
		return nil
	}
	return invalid(id, "events[%s].status_map: unknown canonical status %q", name, mapped)
}

func checkFailureKind(
	id string,
	name string,
	mapped string,
) error {
	if slices.Contains([]string{spec.FailureAuth, spec.FailureLimit, spec.FailureOverloaded}, mapped) {
		return nil
	}
	return invalid(id, "events[%s].status_map: unknown failure kind %q", name, mapped)
}
