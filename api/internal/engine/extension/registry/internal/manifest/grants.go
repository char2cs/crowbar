package manifest

import (
	"bytes"
	"errors"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	grantProcess = "process"
	grantNet     = "net"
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
		return reject(keyGrants, reasonGrantList)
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
		return reject(element(keyGrants, index), reasonGrantShape)
	}
	return g.addEntry(item.Content[0].Value, item.Content[1])
}

func (g *Grants) addFlag(
	index int,
	name string,
) error {
	key := element(keyGrants, index)
	switch name {
	case grantMCP:
		return g.claimMCP(key)
	case grantSecret:
		return g.claimSecret(key)
	}
	return rejectf(key, reasonGrantKind, name)
}

func (g *Grants) claimMCP(key string) error {
	if g.MCP {
		return reject(key, reasonGrantTwice)
	}
	g.MCP = true
	return nil
}

func (g *Grants) claimSecret(key string) error {
	if g.Secret {
		return reject(key, reasonGrantTwice)
	}
	g.Secret = true
	return nil
}

func (g *Grants) addEntry(
	kind string,
	value *yaml.Node,
) error {
	key := member(keyGrants, kind)
	switch kind {
	case grantProcess:
		return g.addProcess(key, value)
	case grantNet:
		return g.addNet(key, value)
	case grantFS:
		return grantChoice(key, value, &g.FS, FSRead, FSReadWrite)
	case grantAgents:
		return grantChoice(key, value, &g.Agents, AgentsStart)
	}
	return rejectf(key, reasonGrantKind, kind)
}

func (g *Grants) addProcess(
	key string,
	value *yaml.Node,
) error {
	if g.Process != nil {
		return reject(key, reasonGrantTwice)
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
		return reject(key, reasonGrantTwice)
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
		return reject(key, reasonGrantValue)
	}
	if *target != "" {
		return reject(key, reasonGrantTwice)
	}
	if err := requireOneOf(key, value.Value, allowed...); err != nil {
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
		return reject(key, err.Error())
	}
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err = decoder.Decode(target); err != nil {
		return scoped(key, classify(err))
	}
	return nil
}

func scoped(
	key string,
	err error,
) error {
	var inner BadPackage
	if !errors.As(err, &inner) || strings.HasPrefix(inner.Key, linePrefix) {
		return reject(key, errorReason(err))
	}
	return reject(member(key, inner.Key), inner.Reason)
}

func errorReason(err error) string {
	var inner BadPackage
	if errors.As(err, &inner) {
		return inner.Reason
	}
	return err.Error()
}
