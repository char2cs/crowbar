package manifest

import (
	"maps"
	"slices"
	"strings"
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

func validateGrants(parsed Manifest) error {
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
	template ProcessTemplate,
) error {
	key := member(member(keyGrants, grantProcess), name)
	if !isToken(name) {
		return reject(key, reasonToken)
	}
	if !isBareProgram(template.Program) {
		return reject(member(key, "program"), reasonProgram)
	}
	if err := validateTemplateLists(key, template); err != nil {
		return err
	}
	return rejectDuplicate(member(key, "env"), template.Env)
}

func validateTemplateLists(
	key string,
	template ProcessTemplate,
) error {
	if slices.Contains(template.DenyArgs, "") {
		return reject(member(key, "deny-args"), reasonEmptyItem)
	}
	for _, setting := range template.AllowConfig {
		if !strings.Contains(setting, configSeparator) {
			return reject(member(key, "allow-config"), reasonConfig)
		}
	}
	for _, variable := range template.Env {
		if !isEnvName(variable) {
			return rejectf(member(key, "env"), reasonEnvName, variable)
		}
	}
	return nil
}

func isBareProgram(program string) bool {
	if slices.Contains([]string{"", currentDir, parentSegment}, program) {
		return false
	}
	return !strings.ContainsAny(program, pathSeparators) && strings.TrimSpace(program) == program
}

func validateNet(hosts []string) error {
	key := member(keyGrants, grantNet)
	if hosts != nil && len(hosts) == 0 {
		return reject(key, reasonNoHosts)
	}
	for _, host := range hosts {
		if !isHost(host) {
			return rejectf(key, reasonHost, host)
		}
	}
	return rejectDuplicate(key, hosts)
}
