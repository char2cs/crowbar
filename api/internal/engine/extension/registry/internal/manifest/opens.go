package manifest

type Opens struct {
	Modal     string         `yaml:"modal"`
	OnClose   string         `yaml:"on-close"`
	When      string         `yaml:"when"`
	NewThread *NewThreadOpen `yaml:"new-thread"`
	IDETab    string         `yaml:"ide-tab"`
	Sidebar   string         `yaml:"sidebar"`
}
