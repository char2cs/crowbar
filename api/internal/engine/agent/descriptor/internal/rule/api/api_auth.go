package api

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkAuth(d *spec.Descriptor) error {
	a := d.Runtime.API.Auth
	if a.BearerEnv != "" && a.BearerPath != "" {
		return text.Invalid(d.ID, "runtime.api.auth sets bearer_env and bearer_path; pick one")
	}
	if a.BearerEnv != "" && !envNamePattern().MatchString(a.BearerEnv) {
		return text.Invalid(d.ID, "runtime.api.auth.bearer_env must name an environment variable, not hold a secret")
	}
	if a.BearerPath != "" && !bearerPathReadable(d) {
		return text.Invalid(d.ID, "runtime.api.auth.bearer_path must be a path into connect output, not hold a secret")
	}
	return nil
}

func bearerPathReadable(d *spec.Descriptor) bool {
	path := d.Runtime.API.Auth.BearerPath
	return pathPattern().MatchString(path) && len(d.Runtime.API.Connect) > 0
}
