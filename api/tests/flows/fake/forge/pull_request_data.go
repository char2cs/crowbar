package main

const (
	seedLogin = "crowbar-seed"
	seedName  = "Crowbar Seed"
)

type pullRequestData struct {
	Protected    []string         `json:"protected"`
	User         *forgeUser       `json:"user"`
	PullRequests []map[string]any `json:"pull_requests"`
}

func (d pullRequestData) identity() forgeUser {
	if d.User == nil {
		return forgeUser{Login: seedLogin, Name: seedName}
	}
	return *d.User
}
