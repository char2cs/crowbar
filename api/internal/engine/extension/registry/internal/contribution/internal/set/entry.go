package set

type Entry struct {
	ID            string
	Name          string
	Author        string
	Description   string
	UIDigest      string
	Contributions Contributions
}
