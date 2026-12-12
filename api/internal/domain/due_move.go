package domain

type DueMove struct {
	Thread    string
	RequestID string
	Target    string
	Owner     ExtensionID
	Origin    Origin
	Values    string
	Note      string
	Parked    bool
}
