// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

// Package topology analyzes dependencies without consulting truth or acceptance.
package topology

import "github.com/tunesmith/cludia/internal/argument"

type Graph map[string][]string

func (g Graph) Add(from, to string) { g[from] = append(g[from], to) }

func Support(d *argument.Document) Graph {
	g := Graph{}
	for _, j := range d.Junctors {
		for _, s := range j.Sources {
			g.Add(s, j.ID)
		}
		g.Add(j.ID, j.Target)
	}
	return g
}

func destination(d argument.Defeat) string {
	if d.Scope == argument.DefeatInference {
		return d.JunctorID
	}
	return d.To
}

// Feedback returns the first defeat internal to a combined SCC, even if inactive.
func Feedback(d *argument.Document) string {
	if len(d.Defeats) == 0 {
		return ""
	}
	g := Support(d)
	for _, a := range d.Defeats {
		g.Add(a.From, destination(a))
	}
	c := g.Components()
	for _, a := range d.Defeats {
		if c.Index[a.From] == c.Index[destination(a)] {
			return a.From
		}
	}
	return ""
}

type Partition struct {
	Groups [][]string // sources first, ties unspecified
	Index  map[string]int
}

// Components uses iterative Kosaraju traversal to avoid recursion on long proofs.
func (g Graph) Components() Partition {
	rev := Graph{}
	for u, vs := range g {
		for _, v := range vs {
			rev.Add(v, u)
		}
	}
	seen := map[string]bool{}
	var order []string
	type frame struct {
		id   string
		next int
	}
	for start := range g {
		if seen[start] {
			continue
		}
		seen[start] = true
		stack := []frame{{id: start}}
		for len(stack) > 0 {
			f := &stack[len(stack)-1]
			if f.next == len(g[f.id]) {
				order = append(order, f.id)
				stack = stack[:len(stack)-1]
				continue
			}
			v := g[f.id][f.next]
			f.next++
			if !seen[v] {
				seen[v] = true
				stack = append(stack, frame{id: v})
			}
		}
	}
	p := Partition{Index: map[string]int{}}
	for i := len(order) - 1; i >= 0; i-- {
		u := order[i]
		if !seen[u] {
			continue
		}
		group := []string{u}
		seen[u] = false
		for k := 0; k < len(group); k++ {
			v := group[k]
			p.Index[v] = len(p.Groups)
			for _, w := range rev[v] {
				if seen[w] {
					seen[w] = false
					group = append(group, w)
				}
			}
		}
		p.Groups = append(p.Groups, group)
	}
	return p
}

// Loops indexes nontrivial SCCs of a bipartite statement/junctor graph.
// Even direct self-support has two vertices.
func (g Graph) Loops() map[string]int {
	p := g.Components()
	for id, i := range p.Index {
		if len(p.Groups[i]) < 2 {
			delete(p.Index, id)
		}
	}
	return p.Index
}
