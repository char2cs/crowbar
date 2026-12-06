package main

type settingsFile struct {
	Hooks      map[string][]settingsMatcher `json:"hooks"`
	StatusLine Hook                         `json:"statusLine"`
}
