package conform

type Runtime struct {
	Spawner  SpawnPlanner
	Screens  ScreenMatcher
	Hooks    HookParser
	Resumes  Resumer
	Argv     ServeArgver
	Serving  ServeOpener
	Versions VersionChecker
}
