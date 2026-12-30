package permission

import (
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	GrantProcess = "process"
	GrantNet     = "net"
	grantFS      = "fs"
	grantAgents  = "agents"
	grantThreads = "threads"
	grantUse     = "use"
	grantMCP     = "mcp"
	grantSecret  = "secret"
	grantWeb     = "web-return"
	grantPrompts = "instructions"

	FSRead           = "read"
	FSReadWrite      = "read-write"
	AgentsStart      = "start"
	AgentsBackground = "background"
	ThreadsRead      = "read"
	UseAny           = "*"

	anyValue = "any"

	entryNodes       = 2
	reasonGrantList  = "must be a list"
	reasonGrantShape = "must be a name or a single-key map"
	reasonGrantKind  = "unknown grant %q"
	reasonGrantTwice = "is granted twice"
	reasonGrantValue = "must be a scalar"
)

type Grants struct {
	Process      map[string]ProcessTemplate
	ProcessAny   bool
	Net          []string
	NetAny       bool
	FS           string
	Agents       string
	Threads      string
	WebReturn    bool
	Use          string
	Instructions bool
	MCP          bool
	Secret       bool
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
	flags := map[string]*bool{
		grantMCP:     &g.MCP,
		grantSecret:  &g.Secret,
		grantWeb:     &g.WebReturn,
		grantPrompts: &g.Instructions,
	}
	granted, known := flags[name]
	if !known {
		return refuse.Rejectf(key, reasonGrantKind, name)
	}
	if *granted {
		return refuse.Reject(key, reasonGrantTwice)
	}
	*granted = true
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
		return grantChoice(key, value, &g.Agents, AgentsStart, AgentsBackground)
	case grantThreads:
		return grantChoice(key, value, &g.Threads, ThreadsRead)
	case grantUse:
		return grantChoice(key, value, &g.Use, UseAny)
	}
	return refuse.Rejectf(key, reasonGrantKind, kind)
}

func (g *Grants) addProcess(
	key string,
	value *yaml.Node,
) error {
	granted := g.ProcessAny || g.Process != nil
	if granted {
		return refuse.Reject(key, reasonGrantTwice)
	}
	if isWord(value, anyValue) {
		g.ProcessAny = true
		return nil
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
	granted := g.NetAny || g.Net != nil
	if granted {
		return refuse.Reject(key, reasonGrantTwice)
	}
	if isWord(value, anyValue) {
		g.NetAny = true
		return nil
	}
	hosts := []string{}
	if err := decodeStrict(key, value, &hosts); err != nil {
		return err
	}
	g.Net = hosts
	return nil
}

func isWord(
	value *yaml.Node,
	word string,
) bool {
	return value.Kind == yaml.ScalarNode && value.Value == word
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
