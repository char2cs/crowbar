package fixture

const (
	seedLogin = "crowbar-seed"
	seedName  = "Crowbar Seed"
)

type PullRequestData struct {
	Protected    []string         `json:"protected"`
	User         *forgeUser       `json:"user"`
	PullRequests []map[string]any `json:"pull_requests"`
}

func (d PullRequestData) Identity() forgeUser {
	if d.User == nil {
		return forgeUser{Login: seedLogin, Name: seedName}
	}
	return *d.User
}
