// Package visual renders deterministic JSON, Graphviz DOT, and Mermaid graph
// topologies and optional run overlays from a compiled manifest and RunProjection
// per WF-VISUAL-001..008.
package visual

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/engine"
	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/manifest"
)

// RenderJSON renders the lossless visualization JSON combining the graph definition
// and optional run overlay (WF-VISUAL-001..007).
func RenderJSON(m *manifest.ApplicationManifest, graphID string, proj *engine.RunProjection) ([]byte, error) {
	g, ok := m.FindGraph(graphID)
	if !ok {
		return nil, fmt.Errorf("graph %q not found in manifest", graphID)
	}
	payload := map[string]any{
		"schema_version":    m.SchemaVersion,
		"definition_digest": m.DefinitionDigest,
		"graph":             g,
	}
	if proj != nil {
		payload["run_overlay"] = buildOverlayMap(g, proj)
	}
	return json.MarshalIndent(payload, "", "  ")
}

// RenderMermaid renders a deterministic Mermaid flowchart with stable IDs, semantic shapes,
// effect badges, and optional run-status annotations (WF-VISUAL-001..004).
func RenderMermaid(m *manifest.ApplicationManifest, graphID string, proj *engine.RunProjection) (string, error) {
	g, ok := m.FindGraph(graphID)
	if !ok {
		return "", fmt.Errorf("graph %q not found in manifest", graphID)
	}
	toolEffects := make(map[string][]string, len(m.Tools))
	for _, t := range m.Tools {
		toolEffects[t.ToolID] = t.Effects
	}
	loopByHeader := make(map[string]manifest.LoopRecord, len(g.Loops))
	for _, l := range g.Loops {
		loopByHeader[l.Header] = l
	}
	nodeStatus := map[string]string{}
	edgeCounts := map[string][3]int64{} // count, firstSeq, lastSeq
	var terminalFailureCode string
	if proj != nil {
		for _, nv := range proj.NodeVisits {
			nodeStatus[nv.NodeID] = nv.Status
		}
		for _, et := range proj.EdgeTraversals {
			cur := edgeCounts[et.EdgeID]
			cur[0]++
			if cur[1] == 0 || et.Sequence < cur[1] {
				cur[1] = et.Sequence
			}
			if et.Sequence > cur[2] {
				cur[2] = et.Sequence
			}
			edgeCounts[et.EdgeID] = cur
		}
		if proj.Terminal != nil && proj.Terminal.Failure != nil {
			terminalFailureCode = proj.Terminal.Failure.Code
		}
	}

	var b strings.Builder
	b.WriteString("flowchart TD\n")
	fmt.Fprintf(&b, "    subgraph %s[\"%s (%s)\"]\n", sanitizeID(g.GraphID), g.GraphID, g.Category)
	for _, n := range g.Nodes {
		id := sanitizeID(n.NodeID)
		short := manifest.NodeShortName(n.NodeID)
		label := fmt.Sprintf("%s [%s]", short, n.Kind)
		if lp, isLoop := loopByHeader[n.NodeID]; isLoop {
			label += fmt.Sprintf(" [loop:%s max=%d]", lp.LoopID, lp.MaxVisits)
		}
		if n.UsesTool != "" {
			if effs := toolEffects[n.UsesTool]; len(effs) > 0 {
				label += " {" + strings.Join(effs, ",") + "}"
			}
		}
		if n.UsesGraph != "" {
			label += " -> " + n.UsesGraph
		}
		if st, has := nodeStatus[n.NodeID]; has {
			if lp, isLoop := loopByHeader[n.NodeID]; isLoop && terminalFailureCode == "LOOP_MAX_VISITS_EXCEEDED" && lp.LoopID != "" {
				label += " (failed: LOOP_MAX_VISITS_EXCEEDED)"
			} else {
				label += " (" + st + ")"
			}
		}
		switch n.Kind {
		case "router":
			fmt.Fprintf(&b, "        %s{\"%s\"}\n", id, escapeLabel(label))
		case "approval":
			fmt.Fprintf(&b, "        %s([\"%s\"])\n", id, escapeLabel(label))
		case "finish":
			fmt.Fprintf(&b, "        %s((\"%s\"))\n", id, escapeLabel(label))
		case "join":
			fmt.Fprintf(&b, "        %s[[\"%s\"]]\n", id, escapeLabel(label))
		default:
			fmt.Fprintf(&b, "        %s[\"%s\"]\n", id, escapeLabel(label))
		}
	}
	for _, ed := range g.Edges {
		fromID := sanitizeID(ed.From)
		toID := sanitizeID(ed.To)
		lbl := ed.On
		if ed.On == "route" && ed.RouteKey != "" {
			lbl = "route:" + ed.RouteKey
		}
		if ed.Label != "" {
			lbl = ed.Label + " (" + lbl + ")"
		}
		if stats, ok := edgeCounts[ed.EdgeID]; ok && stats[0] > 0 {
			lbl += fmt.Sprintf(" [x%d #%d..#%d]", stats[0], stats[1], stats[2])
		}
		fmt.Fprintf(&b, "        %s -->|\"%s\"| %s\n", fromID, escapeLabel(lbl), toID)
	}
	for _, col := range g.Collections {
		selID := sanitizeID(col.Selector)
		itemID := sanitizeID(col.Item)
		joinID := sanitizeID(col.Join)
		fmt.Fprintf(&b, "        %s -->|\"%s\"| %s\n", selID, escapeLabel(fmt.Sprintf("collection:%s (max=%d)", col.CollectionID, col.MaxItems)), itemID)
		fmt.Fprintf(&b, "        %s -->|\"%s\"| %s\n", itemID, escapeLabel("join:"+col.CollectionID), joinID)
	}
	if terminalFailureCode != "" && proj != nil && proj.Terminal != nil && proj.Terminal.Failure != nil {
		failID := sanitizeID(g.GraphID + "#terminal_failure")
		fmt.Fprintf(&b, "        %s[\"TERMINAL %s: %s\"]\n", failID, escapeLabel(proj.Status), escapeLabel(terminalFailureCode))
		if srcNode := lastFailedNodeInGraph(g, proj); srcNode != "" {
			fmt.Fprintf(&b, "        %s -.->|\"%s\"| %s\n", sanitizeID(srcNode), escapeLabel(terminalFailureCode), failID)
		}
	}
	b.WriteString("    end\n")
	return b.String(), nil
}

// RenderDOT renders a deterministic Graphviz DOT digraph (WF-VISUAL-001..004).
func RenderDOT(m *manifest.ApplicationManifest, graphID string, proj *engine.RunProjection) (string, error) {
	g, ok := m.FindGraph(graphID)
	if !ok {
		return "", fmt.Errorf("graph %q not found in manifest", graphID)
	}
	toolEffects := make(map[string][]string, len(m.Tools))
	for _, t := range m.Tools {
		toolEffects[t.ToolID] = t.Effects
	}
	loopByHeader := make(map[string]manifest.LoopRecord, len(g.Loops))
	for _, l := range g.Loops {
		loopByHeader[l.Header] = l
	}
	nodeStatus := map[string]string{}
	edgeCounts := map[string][3]int64{}
	var terminalFailureCode string
	if proj != nil {
		for _, nv := range proj.NodeVisits {
			nodeStatus[nv.NodeID] = nv.Status
		}
		for _, et := range proj.EdgeTraversals {
			cur := edgeCounts[et.EdgeID]
			cur[0]++
			if cur[1] == 0 || et.Sequence < cur[1] {
				cur[1] = et.Sequence
			}
			if et.Sequence > cur[2] {
				cur[2] = et.Sequence
			}
			edgeCounts[et.EdgeID] = cur
		}
		if proj.Terminal != nil && proj.Terminal.Failure != nil {
			terminalFailureCode = proj.Terminal.Failure.Code
		}
	}

	var b strings.Builder
	b.WriteString("digraph wayfoundry {\n")
	b.WriteString("  rankdir=TB;\n")
	fmt.Fprintf(&b, "  subgraph cluster_%s {\n", sanitizeID(g.GraphID))
	fmt.Fprintf(&b, "    label=%q;\n", fmt.Sprintf("%s (%s)", g.GraphID, g.Category))
	for _, n := range g.Nodes {
		id := sanitizeID(n.NodeID)
		short := manifest.NodeShortName(n.NodeID)
		label := fmt.Sprintf("%s\n[%s]", short, n.Kind)
		if lp, isLoop := loopByHeader[n.NodeID]; isLoop {
			label += fmt.Sprintf("\nloop:%s max=%d", lp.LoopID, lp.MaxVisits)
		}
		if n.UsesTool != "" {
			if effs := toolEffects[n.UsesTool]; len(effs) > 0 {
				label += "\n{" + strings.Join(effs, ",") + "}"
			}
		}
		if st, has := nodeStatus[n.NodeID]; has {
			if _, isLoop := loopByHeader[n.NodeID]; isLoop && terminalFailureCode == "LOOP_MAX_VISITS_EXCEEDED" {
				label += "\nstatus=failed (LOOP_MAX_VISITS_EXCEEDED)"
			} else {
				label += "\nstatus=" + st
			}
		}
		shape := "box"
		switch n.Kind {
		case "router":
			shape = "diamond"
		case "approval":
			shape = "hexagon"
		case "finish":
			shape = "doublecircle"
		case "join":
			shape = "invtrapezium"
		}
		fmt.Fprintf(&b, "    %s [shape=%s, label=%q];\n", id, shape, label)
	}
	for _, ed := range g.Edges {
		fromID := sanitizeID(ed.From)
		toID := sanitizeID(ed.To)
		lbl := ed.On
		if ed.On == "route" && ed.RouteKey != "" {
			lbl = "route:" + ed.RouteKey
		}
		if stats, ok := edgeCounts[ed.EdgeID]; ok && stats[0] > 0 {
			lbl += fmt.Sprintf(" x%d (#%d..#%d)", stats[0], stats[1], stats[2])
		}
		fmt.Fprintf(&b, "    %s -> %s [label=%q];\n", fromID, toID, lbl)
	}
	for _, col := range g.Collections {
		selID := sanitizeID(col.Selector)
		itemID := sanitizeID(col.Item)
		joinID := sanitizeID(col.Join)
		fmt.Fprintf(&b, "    %s -> %s [label=%q];\n", selID, itemID, fmt.Sprintf("collection:%s (max=%d)", col.CollectionID, col.MaxItems))
		fmt.Fprintf(&b, "    %s -> %s [label=%q];\n", itemID, joinID, "join:"+col.CollectionID)
	}
	if terminalFailureCode != "" && proj != nil && proj.Terminal != nil && proj.Terminal.Failure != nil {
		failID := sanitizeID(g.GraphID + "#terminal_failure")
		fmt.Fprintf(&b, "    %s [shape=octagon, label=%q];\n", failID, fmt.Sprintf("TERMINAL %s\n%s", proj.Status, terminalFailureCode))
		if srcNode := lastFailedNodeInGraph(g, proj); srcNode != "" {
			fmt.Fprintf(&b, "    %s -> %s [style=dashed, label=%q];\n", sanitizeID(srcNode), failID, terminalFailureCode)
		}
	}
	b.WriteString("  }\n")
	b.WriteString("}\n")
	return b.String(), nil
}

func buildOverlayMap(g manifest.GraphRecord, proj *engine.RunProjection) map[string]any {
	nodeStatuses := make(map[string]string, len(g.Nodes))
	for _, n := range g.Nodes {
		nodeStatuses[n.NodeID] = "pending"
	}
	for _, nv := range proj.NodeVisits {
		if _, ok := nodeStatuses[nv.NodeID]; ok {
			nodeStatuses[nv.NodeID] = nv.Status
		}
	}
	edgeStats := make(map[string]map[string]int64)
	for _, et := range proj.EdgeTraversals {
		st, ok := edgeStats[et.EdgeID]
		if !ok {
			st = map[string]int64{"count": 0, "first_sequence": et.Sequence, "last_sequence": et.Sequence}
			edgeStats[et.EdgeID] = st
		}
		st["count"]++
		if et.Sequence < st["first_sequence"] {
			st["first_sequence"] = et.Sequence
		}
		if et.Sequence > st["last_sequence"] {
			st["last_sequence"] = et.Sequence
		}
	}
	activeNodes := append([]string(nil), proj.Current.ActiveNodeIDs...)
	sort.Strings(activeNodes)
	out := map[string]any{
		"run_id":          proj.RunID,
		"run_status":      proj.Status,
		"as_of_sequence":  proj.ObservedThroughSequence,
		"active_nodes":    activeNodes,
		"node_statuses":   nodeStatuses,
		"edge_traversals": edgeStats,
	}
	if proj.Terminal != nil && proj.Terminal.Failure != nil {
		out["terminal_failure"] = proj.Terminal.Failure
	}
	return out
}

func sanitizeID(id string) string {
	r := strings.NewReplacer("/", "_", "-", "_", "#", "__", ".", "_")
	return "n_" + r.Replace(id)
}

func escapeLabel(s string) string {
	return strings.ReplaceAll(s, `"`, `'`)
}

func lastFailedNodeInGraph(g manifest.GraphRecord, proj *engine.RunProjection) string {
	if proj == nil {
		return ""
	}
	inGraph := make(map[string]bool, len(g.Nodes))
	for _, n := range g.Nodes {
		inGraph[n.NodeID] = true
	}
	loopHeaders := make(map[string]bool, len(g.Loops))
	for _, l := range g.Loops {
		loopHeaders[l.Header] = true
	}
	var lastFailed, lastLoopHeader, lastAny string
	for _, nv := range proj.NodeVisits {
		if !inGraph[nv.NodeID] {
			continue
		}
		lastAny = nv.NodeID
		if loopHeaders[nv.NodeID] {
			lastLoopHeader = nv.NodeID
		}
		switch nv.Status {
		case "failed", "partially_completed", "outcome_unknown", "cancelled":
			lastFailed = nv.NodeID
		}
	}
	if lastFailed != "" {
		return lastFailed
	}
	if proj.Terminal != nil && proj.Terminal.Failure != nil && proj.Terminal.Failure.Code == "LOOP_MAX_VISITS_EXCEEDED" && lastLoopHeader != "" {
		return lastLoopHeader
	}
	return lastAny
}
