package thread

type Ports struct {
	Creator       Creator
	Submitter     Submitter
	Retrier       Retrier
	Mover         Mover
	Deleter       Deleter
	Registry      Registry
	Settings      Settings
	SurfaceSetter SurfaceSetter
	MoveCanceller MoveCanceller
	Prompter      Prompter
	Answerer      Answerer
	Stopper       Stopper
	Resumer       Resumer
	Storage       Storage
	Chunker       Chunker
	Snapshots     Snapshots
	Pages         Pages
	Evidence      Evidence
	Surface       TelemetrySurface
}
