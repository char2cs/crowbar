package spawnport

type SpawnInjections interface {
	Record(
		runnerID string,
		documents ...string,
	)
	Forget(
		runnerID string,
	)
}
