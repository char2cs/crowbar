package document

type Action struct {
	ID        string   `yaml:"id"`
	Surface   string   `yaml:"surface"`
	Placement string   `yaml:"placement"`
	Label     string   `yaml:"label"`
	Icon      string   `yaml:"icon"`
	Tooltip   string   `yaml:"tooltip"`
	Order     string   `yaml:"order"`
	Parent    string   `yaml:"parent"`
	On        string   `yaml:"on"`
	Input     *Input   `yaml:"input"`
	Hold      bool     `yaml:"hold"`
	Retry     bool     `yaml:"retry"`
	Opens     *Opens   `yaml:"opens"`
	Confirm   *Confirm `yaml:"confirm"`
}

type Confirm struct {
	Title        string `yaml:"title"`
	Body         string `yaml:"body"`
	ConfirmLabel string `yaml:"confirm-label"`
	Destructive  bool   `yaml:"destructive"`
}

type Input struct {
	Directory *DirectoryInput `yaml:"directory"`
}

type DirectoryInput struct {
	Title  string `yaml:"title"`
	Submit string `yaml:"submit"`
}

type Opens struct {
	Modal     string         `yaml:"modal"`
	OnClose   string         `yaml:"on-close"`
	When      string         `yaml:"when"`
	NewThread *NewThreadOpen `yaml:"new-thread"`
	IDETab    string         `yaml:"ide-tab"`
	Sidebar   string         `yaml:"sidebar"`
}

type NewThreadOpen struct {
	Mode string `yaml:"mode"`
}

type Command struct {
	ID         string `yaml:"id"`
	Title      string `yaml:"title"`
	When       string `yaml:"when"`
	Keybinding string `yaml:"keybinding"`
	Opens      *Opens `yaml:"opens"`
}
