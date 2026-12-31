// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package evaluation

import (
	"github.com/tunesmith/cludia/internal/argument"
	"github.com/tunesmith/cludia/internal/topology"
)

type Status string

const (
	Independent Status = "independent"
	Circular    Status = "circular"
	Defeated    Status = "defeated"
	Unproven    Status = "unproven"
	Unsupported Status = "unsupported_loop"
	Downstream  Status = "depends_on_unsupported_loop"
)

type network struct {
	facts  map[string]argument.Truth
	inputs map[string][]string
	and    map[string]bool
	links  topology.Graph
}

func build(doc *argument.Document, blocked map[string]bool, disabled map[InferenceEdge]bool) network {
	n := network{map[string]argument.Truth{}, map[string][]string{}, map[string]bool{}, topology.Graph{}}
	incoming := incomingSupport(doc)
	for _, j := range doc.Junctors {
		n.inputs[j.ID] = j.Sources
		n.and[j.ID] = j.Connector == argument.ConnectorAND
		if !blocked[j.Target] && !disabled[InferenceEdge{j.ID, j.Target}] {
			n.inputs[j.Target] = append(n.inputs[j.Target], j.ID)
		}
	}
	for _, s := range doc.Statements {
		switch {
		case blocked[s.ID]:
			n.facts[s.ID] = argument.TruthFalse
		case incoming[s.ID] == 0:
			n.facts[s.ID] = argument.TruthUnknown
			if s.Role == argument.RolePremise || s.Role == argument.RoleCounterpoint {
				n.facts[s.ID] = s.Truth
			}
		case len(n.inputs[s.ID]) == 0:
			n.facts[s.ID] = argument.TruthFalse
		}
	}
	for id, inputs := range n.inputs {
		for _, src := range inputs {
			n.links.Add(src, id)
		}
	}
	return n
}

type solution struct {
	truth map[string]argument.Truth
	depth map[string]int
}

// Only settled gates transmit evidence. The FIFO gives a finite proof depth
// for each true node. An exclusion reuses settled inputs outside its SCC.
func (n network) solve(closeUnknown bool, members []string, omit string, actual solution) solution {
	s := solution{map[string]argument.Truth{}, map[string]int{}}
	pending := map[string]int{}
	var queue []string
	seed := func(id string, t argument.Truth) {
		if closeUnknown && t == argument.TruthUnknown {
			t = argument.TruthFalse
		}
		s.truth[id] = t
		if t != argument.TruthUnknown {
			queue = append(queue, id)
		}
	}
	if members == nil {
		for id, t := range n.facts {
			seed(id, t)
		}
		for id, in := range n.inputs {
			pending[id] = len(in)
			s.truth[id] = argument.TruthUnknown
		}
	} else {
		for _, id := range members {
			pending[id] = len(n.inputs[id])
			s.truth[id] = argument.TruthUnknown
		}
		delete(pending, omit)
		for _, id := range members {
			for _, src := range n.inputs[id] {
				if _, local := s.truth[src]; !local {
					seed(src, actual.truth[src])
				}
			}
		}
	}
	for i := 0; i < len(queue); i++ {
		u := queue[i]
		t := s.truth[u]
		for _, v := range n.links[u] {
			if pending[v] == 0 {
				continue
			}
			pending[v]--
			decisive := (n.and[v] && t == argument.TruthFalse) || (!n.and[v] && t == argument.TruthTrue)
			if pending[v] == 0 || decisive {
				pending[v] = 0
				s.truth[v] = t
				s.depth[v] = s.depth[u] + 1
				queue = append(queue, v)
			}
		}
	}
	return s
}

func (n network) diagnose(doc *argument.Document, actual solution, blocked map[string]bool, disabled map[InferenceEdge]bool) (map[string]Status, map[string]JunctorResult) {
	warnings := map[string]Status{}
	uses := map[string]JunctorResult{}
	candidates := map[string][]argument.Junctor{}
	for _, j := range doc.Junctors {
		r := JunctorResult{ID: j.ID, Target: j.Target, EffectiveTruth: actual.truth[j.ID], Status: Unproven}
		if blocked[j.Target] || disabled[InferenceEdge{j.ID, j.Target}] {
			r.Status = Defeated
		} else if r.EffectiveTruth == argument.TruthTrue {
			r.Status = Independent
			// An earlier proof cannot have used its result.
			if actual.depth[j.ID] > actual.depth[j.Target] {
				candidates[j.Target] = append(candidates[j.Target], j)
			}
		}
		uses[j.ID] = r
	}
	p := n.links.Components()
	cyclic := false
	for i, group := range p.Groups {
		if len(group) < 2 {
			continue
		}
		cyclic = true
		for _, target := range group {
			var absent solution
			for _, j := range candidates[target] {
				if p.Index[j.ID] != i {
					continue
				}
				if absent.truth == nil {
					absent = n.solve(false, group, target, actual)
				}
				if absent.truth[j.ID] == argument.TruthTrue {
					continue
				}
				r := uses[j.ID]
				r.Status = Circular
				for _, src := range j.Sources {
					if actual.truth[src] == argument.TruthTrue && absent.truth[src] != argument.TruthTrue {
						r.CircularSources = append(r.CircularSources, src)
					}
				}
				uses[j.ID] = r
				warnings[target] = Circular
			}
		}
	}
	if !cyclic {
		return warnings, uses
	}
	// Closing unknown leaves distinguishes a missing prerequisite from
	// an assumption that would sustain itself. Never publish this pass's truth.
	closed := n.solve(true, nil, "", solution{}).truth
	residual := topology.Graph{}
	for u, vs := range n.links {
		if closed[u] == argument.TruthUnknown {
			for _, v := range vs {
				if closed[v] == argument.TruthUnknown {
					residual.Add(u, v)
				}
			}
		}
	}
	loops := residual.Loops()
	for _, s := range doc.Statements {
		if closed[s.ID] == argument.TruthUnknown {
			warnings[s.ID] = Downstream
			if _, ok := loops[s.ID]; ok {
				warnings[s.ID] = Unsupported
			}
		}
	}
	for id, r := range uses {
		if _, ok := loops[id]; ok && r.Status == Unproven {
			r.Status = Unsupported
			uses[id] = r
		}
	}
	return warnings, uses
}
