package planrule

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

const (
	cycleRule    = 20
	cycleMessage = "import cycle %s"
	tsSuffix     = ".ts"
	tsxSuffix    = ".tsx"
)

func cycleFindings(
	file string,
	loaded plan,
) (findings []finding.Finding) {
	graph := goGraph(loaded)
	for _, component := range stronglyConnected(graph) {
		start := slices.Min(component)
		cycle := shortestCycle(graph, component, start)
		if cycle == nil {
			continue
		}
		message := fmt.Sprintf(cycleMessage, strings.Join(cycle, " -> "))
		findings = append(findings, finding.Finding{Path: file, Line: firstLine, Rule: cycleRule, Message: message})
	}
	slices.SortFunc(findings, compareMessages)
	return findings
}

func compareMessages(
	left finding.Finding,
	right finding.Finding,
) int {
	return strings.Compare(left.Message, right.Message)
}

func goGraph(loaded plan) (graph map[string][]string) {
	scripts := scriptDirs(loaded.Folders)
	graph = map[string][]string{}
	for from, targets := range loaded.Imports {
		if _, script := scripts[from]; !script {
			graph[from] = withoutScripts(targets, scripts)
		}
	}
	return graph
}

func withoutScripts(
	targets []string,
	scripts map[string]struct{},
) []string {
	return slices.DeleteFunc(slices.Clone(targets), func(to string) bool {
		_, script := scripts[to]
		return script
	})
}

func scriptDirs(folders map[string][]string) (scripts map[string]struct{}) {
	scripts = map[string]struct{}{}
	for dir, files := range folders {
		if slices.ContainsFunc(files, isScriptFile) {
			scripts[dir] = struct{}{}
		}
	}
	return scripts
}

func isScriptFile(file string) bool {
	extension := path.Ext(file)
	return extension == tsSuffix || extension == tsxSuffix
}

func shortestCycle(
	graph map[string][]string,
	component []string,
	start string,
) []string {
	members := map[string]struct{}{}
	for _, member := range component {
		members[member] = struct{}{}
	}
	parent := map[string]string{start: start}
	queue := []string{start}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if slices.Contains(graph[node], start) {
			return append(trail(parent, node, start), start)
		}
		for _, next := range graph[node] {
			queue = append(queue, discover(parent, members, node, next)...)
		}
	}
	return nil
}

func discover(
	parent map[string]string,
	members map[string]struct{},
	node string,
	next string,
) []string {
	_, seen := parent[next]
	_, member := members[next]
	if seen || !member {
		return nil
	}
	parent[next] = node
	return []string{next}
}

func trail(
	parent map[string]string,
	node string,
	start string,
) (steps []string) {
	steps = []string{node}
	for node != start {
		node = parent[node]
		steps = append(steps, node)
	}
	slices.Reverse(steps)
	return steps
}
