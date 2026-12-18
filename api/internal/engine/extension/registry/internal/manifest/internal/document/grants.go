package document

import (
	"bytes"
	"errors"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	GrantProcess = "process"
	GrantNet     = "net"
	grantFS      = "fs"
	grantAgents  = "agents"
	grantMCP     = "mcp"
	grantSecret  = "secret"

	FSRead      = "read"
	FSReadWrite = "read-write"
	AgentsStart = "start"

	entryNodes       = 2
	reasonGrantList  = "must be a list"
	reasonGrantShape = "must be a name or a single-key map"
	reasonGrantKind  = "unknown grant %q"
	reasonGrantTwice = "is granted twice"
	reasonGrantValue = "must be a scalar"
)

type Grants struct {
	Process map[string]ProcessTemplate
	Net     []string
	FS      string
	Agents  string
	MCP     bool
	Secret  bool
}

func (g *Grants) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.SequenceNode {
		return refuse.Reject(refuse.KeyGrants, reasonGrantList)
	}
	for index, item := range node.Content {
		if err := g.add(index, item); err != nil {
			return err
		}
	}
	return nil
}

func (g *Grants) add(
	index int,
	item *yaml.Node,
) error {
	if item.Kind == yaml.ScalarNode {
		return g.addFlag(index, item.Value)
	}
	isEntry := item.Kind == yaml.MappingNode && len(item.Content) == entryNodes
	if !isEntry {
		return refuse.Reject(refuse.Element(refuse.KeyGrants, index), reasonGrantShape)
	}
	return g.addEntry(item.Content[0].Value, item.Content[1])
}

func (g *Grants) addFlag(
	index int,
	name string,
) error {
	key := refuse.Element(refuse.KeyGrants, index)
	switch name {
	case grantMCP:
		return g.claimMCP(key)
	case grantSecret:
		return g.claimSecret(key)
	}
	return refuse.Rejectf(key, reasonGrantKind, name)
}

func (g *Grants) claimMCP(key string) error {
	if g.MCP {
		return refuse.Reject(key, reasonGrantTwice)
	}
	g.MCP = true
	return nil
}

func (g *Grants) claimSecret(key string) error {
	if g.Secret {
		return refuse.Reject(key, reasonGrantTwice)
	}
	g.Secret = true
	return nil
}

func (g *Grants) addEntry(
	kind string,
	value *yaml.Node,
) error {
	key := refuse.Member(refuse.KeyGrants, kind)
	switch kind {
	case GrantProcess:
		return g.addProcess(key, value)
	case GrantNet:
		return g.addNet(key, value)
	case grantFS:
		return grantChoice(key, value, &g.FS, FSRead, FSReadWrite)
	case grantAgents:
		return grantChoice(key, value, &g.Agents, AgentsStart)
	}
	return refuse.Rejectf(key, reasonGrantKind, kind)
}

func (g *Grants) addProcess(
	key string,
	value *yaml.Node,
) error {
	if g.Process != nil {
		return refuse.Reject(key, reasonGrantTwice)
	}
	templates := map[string]ProcessTemplate{}
	if err := decodeStrict(key, value, &templates); err != nil {
		return err
	}
	g.Process = templates
	return nil
}

func (g *Grants) addNet(
	key string,
	value *yaml.Node,
) error {
	if g.Net != nil {
		return refuse.Reject(key, reasonGrantTwice)
	}
	hosts := []string{}
	if err := decodeStrict(key, value, &hosts); err != nil {
		return err
	}
	g.Net = hosts
	return nil
}

func grantChoice(
	key string,
	value *yaml.Node,
	target *string,
	allowed ...string,
) error {
	if value.Kind != yaml.ScalarNode {
		return refuse.Reject(key, reasonGrantValue)
	}
	if *target != "" {
		return refuse.Reject(key, reasonGrantTwice)
	}
	if err := refuse.OneOf(key, value.Value, allowed...); err != nil {
		return err
	}
	*target = value.Value
	return nil
}

func decodeStrict(
	key string,
	node *yaml.Node,
	target any,
) error {
	raw, err := yaml.Marshal(node)
	if err != nil {
		return refuse.Reject(key, err.Error())
	}
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err = decoder.Decode(target); err != nil {
		return scoped(key, refuse.Classify(err))
	}
	return nil
}

func scoped(
	key string,
	err error,
) error {
	var inner refuse.BadPackage
	if !errors.As(err, &inner) || strings.HasPrefix(inner.Key, refuse.LinePrefix) {
		return refuse.Reject(key, errorReason(err))
	}
	return refuse.Reject(refuse.Member(key, inner.Key), inner.Reason)
}

func errorReason(err error) string {
	var inner refuse.BadPackage
	if errors.As(err, &inner) {
		return inner.Reason
	}
	return err.Error()
}

type ProcessTemplate struct {
	Program     string   `yaml:"program"`
	DenyArgs    []string `yaml:"deny-args"`
	AllowConfig []string `yaml:"allow-config"`
	Env         []string `yaml:"env"`
}
