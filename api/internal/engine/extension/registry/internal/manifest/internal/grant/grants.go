package grant

import (
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/file"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	reasonProgram   = "must be a bare program name, not a path"
	reasonEmptyItem = "must not hold an empty entry"
	reasonConfig    = "must be key=value"
	reasonEnvName   = "%q is not an environment variable name"
	reasonHost      = "%q is not a host name"
	reasonNoHosts   = "must list at least one host"
	configSeparator = "="
	pathSeparators  = "/\\"
	currentDir      = "."
)

func Check(parsed document.Manifest) error {
	grants := parsed.Grants
	for _, name := range slices.Sorted(maps.Keys(grants.Process)) {
		if err := validateTemplate(name, grants.Process[name]); err != nil {
			return err
		}
	}
	return validateNet(grants.Net)
}

func validateTemplate(
	name string,
	template document.ProcessTemplate,
) error {
	key := refuse.Member(refuse.Member(refuse.KeyGrants, document.GrantProcess), name)
	if !charset.IsToken(name) {
		return refuse.Reject(key, refuse.ReasonToken)
	}
	if !isBareProgram(template.Program) {
		return refuse.Reject(refuse.Member(key, "program"), reasonProgram)
	}
	if err := validateTemplateLists(key, template); err != nil {
		return err
	}
	return refuse.Duplicate(refuse.Member(key, "env"), template.Env)
}

func validateTemplateLists(
	key string,
	template document.ProcessTemplate,
) error {
	if slices.Contains(template.DenyArgs, "") {
		return refuse.Reject(refuse.Member(key, "deny-args"), reasonEmptyItem)
	}
	for _, setting := range template.AllowConfig {
		if !strings.Contains(setting, configSeparator) {
			return refuse.Reject(refuse.Member(key, "allow-config"), reasonConfig)
		}
	}
	for _, variable := range template.Env {
		if !charset.IsEnvName(variable) {
			return refuse.Rejectf(refuse.Member(key, "env"), reasonEnvName, variable)
		}
	}
	return nil
}

func isBareProgram(program string) bool {
	if slices.Contains([]string{"", currentDir, file.ParentSegment}, program) {
		return false
	}
	return !strings.ContainsAny(program, pathSeparators) && strings.TrimSpace(program) == program
}

func validateNet(hosts []string) error {
	key := refuse.Member(refuse.KeyGrants, document.GrantNet)
	if hosts != nil && len(hosts) == 0 {
		return refuse.Reject(key, reasonNoHosts)
	}
	for _, host := range hosts {
		if !charset.IsHost(host) {
			return refuse.Rejectf(key, reasonHost, host)
		}
	}
	return refuse.Duplicate(key, hosts)
}
