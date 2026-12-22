package app

import "github.com/char2cs/crowbar/api/internal/app/dependency"

type (
	Inputs       = dependency.Inputs
	Repositories = dependency.Repositories
)

var NewRepositories = dependency.NewRepositories
