package planrule

import (
	"maps"
	"slices"
)

type tarjan struct {
	graph   map[string][]string
	index   map[string]int
	low     map[string]int
	onStack map[string]bool
	stack   []string
	found   [][]string
}

func stronglyConnected(graph map[string][]string) [][]string {
	walker := &tarjan{
		graph:   graph,
		index:   map[string]int{},
		low:     map[string]int{},
		onStack: map[string]bool{},
	}
	for _, node := range slices.Sorted(maps.Keys(graph)) {
		walker.start(node)
	}
	return walker.found
}

func (walker *tarjan) start(node string) {
	if _, seen := walker.index[node]; !seen {
		walker.visit(node)
	}
}

func (walker *tarjan) visit(node string) {
	walker.index[node] = len(walker.index)
	walker.low[node] = walker.index[node]
	walker.stack = append(walker.stack, node)
	walker.onStack[node] = true
	for _, next := range walker.graph[node] {
		walker.follow(node, next)
	}
	if walker.low[node] == walker.index[node] {
		walker.close(node)
	}
}

func (walker *tarjan) follow(
	node string,
	next string,
) {
	if _, seen := walker.index[next]; !seen {
		walker.visit(next)
		walker.low[node] = min(walker.low[node], walker.low[next])
		return
	}
	if walker.onStack[next] {
		walker.low[node] = min(walker.low[node], walker.index[next])
	}
}

func (walker *tarjan) close(root string) {
	var component []string
	for {
		top := walker.stack[len(walker.stack)-1]
		walker.stack = walker.stack[:len(walker.stack)-1]
		walker.onStack[top] = false
		component = append(component, top)
		if top == root {
			break
		}
	}
	walker.found = append(walker.found, component)
}
