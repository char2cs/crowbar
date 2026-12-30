package fault

type Site struct {
	Name string
	Tool string
}

func GitHub() Site {
	return Site{Name: "GitHub", Tool: "gh"}
}

func GitLab() Site {
	return Site{Name: "GitLab", Tool: "glab"}
}
