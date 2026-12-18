package abandonfix

type FakeInjections struct {
	Recorded map[string][]string
	Forgot   []string
}

func (i *FakeInjections) Record(
	runnerID string,
	documents ...string,
) {
	if i.Recorded == nil {
		i.Recorded = map[string][]string{}
	}
	i.Recorded[runnerID] = append(i.Recorded[runnerID], documents...)
}

func (i *FakeInjections) Forget(
	runnerID string,
) {
	i.Forgot = append(i.Forgot, runnerID)
}
