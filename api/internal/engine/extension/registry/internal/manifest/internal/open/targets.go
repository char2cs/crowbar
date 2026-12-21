package open

type Targets struct {
	Modal     string     `yaml:"modal"`
	OnClose   string     `yaml:"on-close"`
	When      string     `yaml:"when"`
	NewThread *NewThread `yaml:"new-thread"`
	IDETab    string     `yaml:"ide-tab"`
	Sidebar   string     `yaml:"sidebar"`
}
