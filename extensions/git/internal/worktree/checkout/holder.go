package checkout

const (
	ReasonHeldOutside = "held outside this Space"
	ReasonHeldManaged = "branch is checked out in another Crowbar workspace"
	ReasonHeldAt      = "branch %s is checked out at %s"
)

type Repair int

const (
	RepairNone Repair = iota
	RepairRetry
	RepairDetach
)

type Holder struct {
	Kind HolderKind
	Path string
}

func (h Holder) Repair(insideSpace bool) Repair {
	switch {
	case h.Kind == Free || h.Kind == HeldByManaged:
		return RepairRetry
	case insideSpace:
		return RepairDetach
	}
	return RepairNone
}
