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
		if !scripts[from] {
			graph[from] = slices.DeleteFunc(slices.Clone(targets), func(to string) bool {
				return scripts[to]
			})
		}
	}
	return graph
}

func scriptDirs(folders map[string][]string) (scripts map[string]bool) {
	scripts = map[string]bool{}
	for dir, files := range folders {
		scripts[dir] = slices.ContainsFunc(files, isScriptFile)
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
	members := map[string]bool{}
	for _, member := range component {
		members[member] = true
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
	members map[string]bool,
	node string,
	next string,
) []string {
	if _, seen := parent[next]; seen || !members[next] {
		return nil
	}
	parent[next] = node
	return []string{next}
}

func trail(
	parent map[string]string,
	node string,
	start string,
) []string {
	steps := []string{node}
	for node != start {
		node = parent[node]
		steps = append(steps, node)
	}
	slices.Reverse(steps)
	return steps
}
