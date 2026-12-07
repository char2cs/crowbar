package contribution

type Action struct {
	ID        string
	Surface   string
	Placement string
	Label     string
	Icon      string
	Tooltip   string
	Order     string
	Parent    string
	On        string
	Input     *DirectoryInput
	Hold      bool
	Retry     bool
	Opens     *Opens
	Confirm   *Confirm
}
