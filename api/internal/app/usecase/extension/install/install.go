package install

func New(
	installer Installer,
	records Records,
) Installs {
	return &installService{installer: installer, records: records}
}
