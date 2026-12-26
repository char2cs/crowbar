package guard

type Guard struct {
	Admission
	Pending
}

func New(
	deps Deps,
) Guard {
	guarded := &guarding{deps: deps}
	return Guard{Admission: guarded, Pending: guarded}
}
