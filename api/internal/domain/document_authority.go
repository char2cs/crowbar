package domain

type DocumentAuthority string

const (
	DocumentAuthorityWorkspace DocumentAuthority = "workspace"
	DocumentAuthorityHost      DocumentAuthority = "host"
)
