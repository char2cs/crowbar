package thread

import "context"

type Thread struct {
	deps       CreateDeps
	tombstones deleteTombstones
}

func New(
	ctx context.Context,
	deps CreateDeps,
) (
	*Thread,
	error,
) {
	stones, err := openTombstones(ctx, deps.DB)
	if err != nil {
		return nil, err
	}
	return &Thread{deps: deps, tombstones: stones}, nil
}

func (t *Thread) Get(
	ctx context.Context,
	id string,
) (
	Record,
	error,
) {
	return t.deps.Records.Get(ctx, id)
}

func (t *Thread) State(
	ctx context.Context,
	id string,
) (
	string,
	error,
) {
	record, err := t.deps.Records.Get(ctx, id)
	if err != nil {
		return "", err
	}
	state := stateOf(record)
	if state == StateReady && t.deps.Running.Is(id) {
		return StateRunning, nil
	}
	return state, nil
}

func stateOf(
	record Record,
) string {
	if record.State == "" {
		return StateReady
	}
	return record.State
}
