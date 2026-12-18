package main

import (
	"fmt"
	"sort"
	"strings"
)

// Node is a process with its attached children.
type Node struct {
	Process
	Children []*Node
}

// BuildTree links processes by parent id and returns the node for rootPID.
func BuildTree(processes []Process, rootPID int) (*Node, error) {
	nodes := make(map[int]*Node, len(processes))
	for _, proc := range processes {
		p := proc
		nodes[p.PID] = &Node{Process: p}
	}
	root, ok := nodes[rootPID]
	if !ok {
		return nil, fmt.Errorf("root pid %d not found", rootPID)
	}

	for pid, node := range nodes {
		if pid == rootPID {
			continue
		}
		parent, ok := nodes[node.PPID]
		if !ok {
			continue
		}
		parent.Children = append(parent.Children, node)
	}
	for _, node := range nodes {
		sort.Slice(node.Children, func(i, j int) bool {
			return node.Children[i].PID < node.Children[j].PID
		})
	}
	return root, nil
}

// RenderLines returns an indented tree. A non-empty name filter keeps matching
// nodes and the ancestors required to reach them. maxDepth is relative to root.
func RenderLines(root *Node, nameFilter string, maxDepth int) []string {
	if root == nil || maxDepth < 0 {
		return nil
	}
	filter := strings.ToLower(strings.TrimSpace(nameFilter))

	var render func(*Node, int) ([]string, bool)
	render = func(node *Node, depth int) ([]string, bool) {
		if depth > maxDepth {
			return nil, false
		}
		var childLines []string
		for _, child := range node.Children {
			if lines, ok := render(child, depth+1); ok {
				childLines = append(childLines, lines...)
			}
		}
		matches := filter == "" || strings.Contains(strings.ToLower(node.Name), filter)
		if !matches && len(childLines) == 0 {
			return nil, false
		}
		line := fmt.Sprintf("%s%d %s", strings.Repeat("  ", depth), node.PID, node.Name)
		return append([]string{line}, childLines...), true
	}

	lines, _ := render(root, 0)
	return lines
}
