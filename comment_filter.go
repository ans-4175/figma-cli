package main

import (
	"encoding/json"
)

// subtreeIDs returns nodeID and every descendant id from a /v1/files/<key>/nodes?ids=<nodeID> response.
// A node that no longer exists yields just its own id.
func subtreeIDs(nodesRaw json.RawMessage, nodeID string) (map[string]bool, error) {
	var resp struct {
		Nodes map[string]*struct {
			Document map[string]any `json:"document"`
		} `json:"nodes"`
	}
	if err := json.Unmarshal(nodesRaw, &resp); err != nil {
		return nil, err
	}
	ids := map[string]bool{nodeID: true}
	wrap, ok := resp.Nodes[nodeID]
	if !ok || wrap == nil || wrap.Document == nil {
		return ids, nil // deleted node: comments can still be pinned to its id
	}
	var walk func(n map[string]any)
	walk = func(n map[string]any) {
		if id, ok := n["id"].(string); ok && id != "" {
			ids[id] = true
		}
		if kids, ok := n["children"].([]any); ok {
			for _, k := range kids {
				if m, ok := k.(map[string]any); ok {
					walk(m)
				}
			}
		}
	}
	walk(wrap.Document)
	return ids, nil
}

// filterCommentsByNodes keeps comments whose client_meta.node_id is in ids, plus replies (parent_id) to a kept
// comment. Every other field of the response and of each comment is preserved as-is.
func filterCommentsByNodes(raw json.RawMessage, ids map[string]bool) (json.RawMessage, error) {
	var resp map[string]json.RawMessage
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	var comments []json.RawMessage
	if c, ok := resp["comments"]; ok && len(c) > 0 && string(c) != "null" {
		if err := json.Unmarshal(c, &comments); err != nil {
			return nil, err
		}
	}
	type head struct {
		ID         string `json:"id"`
		ParentID   string `json:"parent_id"`
		ClientMeta struct {
			NodeID string `json:"node_id"`
		} `json:"client_meta"`
	}
	heads := make([]head, len(comments))
	kept := map[string]bool{}
	for i, c := range comments {
		_ = json.Unmarshal(c, &heads[i]) // client_meta can be a plain vector; node_id stays empty then
		if heads[i].ParentID == "" && ids[heads[i].ClientMeta.NodeID] {
			kept[heads[i].ID] = true
		}
	}
	out := []json.RawMessage{}
	for i, c := range comments {
		if kept[heads[i].ID] || (heads[i].ParentID != "" && kept[heads[i].ParentID]) {
			out = append(out, c)
		}
	}
	filtered, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	resp["comments"] = filtered
	return json.Marshal(resp)
}
