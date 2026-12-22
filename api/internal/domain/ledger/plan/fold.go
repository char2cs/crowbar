package plan

import (
	"cmp"
	"slices"
)

const StepRemoved = "removed"

func Fold(
	items []Item,
	p Plan,
) []Item {
	if p.Op != Upsert {
		return slices.Clone(p.Items)
	}
	out := slices.Clone(items)
	for _, step := range p.Items {
		at := slices.IndexFunc(out, func(i Item) bool { return i.ID == step.ID && step.ID != "" })
		switch {
		case step.Status == StepRemoved && at >= 0:
			out = slices.Delete(out, at, at+1)
		case step.Status == StepRemoved:
		case at >= 0:
			cur := &out[at]
			cur.Text, cur.Detail, cur.Status = cmp.Or(step.Text, cur.Text), cmp.Or(step.Detail, cur.Detail), cmp.Or(step.Status, cur.Status)
		default:
			out = append(out, step)
		}
	}
	return out
}
