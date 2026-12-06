package hermesfake

type Deps struct {
	Sleep Sleeper
	Exit  Exiter
	Spawn Spawner
}
