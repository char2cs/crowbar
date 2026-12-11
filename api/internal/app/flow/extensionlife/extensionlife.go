package extensionlife

type Extensionlife struct {
	packages CommandPackages
	power    CommandPower
	spaces   CommandSpaces
	folders  CommandFolders
	settings CommandSettings
	storage  CommandStorage
	secrets  CommandSecrets
}

func New(
	packages CommandPackages,
	power CommandPower,
	spaces CommandSpaces,
	folders CommandFolders,
	settings CommandSettings,
	storage CommandStorage,
	secrets CommandSecrets,
) *Extensionlife {
	return &Extensionlife{
		packages: packages,
		power:    power,
		spaces:   spaces,
		folders:  folders,
		settings: settings,
		storage:  storage,
		secrets:  secrets,
	}
}
