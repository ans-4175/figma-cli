package main

import (
	"encoding/json"
	"testing"
)

const nodesFixture = `{"nodes":{"1:1":{"document":{"id":"1:1","type":"FRAME","children":[
 {"id":"1:2","type":"TEXT"},{"id":"1:3","type":"GROUP","children":[{"id":"1:4","type":"RECTANGLE"}]}]}}}}`

const commentsFixture = `{"comments":[
 {"id":"c1","message":"on frame","client_meta":{"node_id":"1:1","node_offset":{"x":1,"y":2}}},
 {"id":"c2","message":"on deep child","client_meta":{"node_id":"1:4"}},
 {"id":"c3","message":"elsewhere","client_meta":{"node_id":"9:9"}},
 {"id":"c4","message":"canvas vector","client_meta":{"x":10,"y":20}},
 {"id":"r1","message":"reply to c2","parent_id":"c2","client_meta":null},
 {"id":"r2","message":"reply to c3","parent_id":"c3"}
],"cursor":{"x":1}}`

func ids(t *testing.T, raw json.RawMessage) []string {
	t.Helper()
	var r struct {
		Comments []struct {
			ID string `json:"id"`
		} `json:"comments"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, c := range r.Comments {
		out = append(out, c.ID)
	}
	return out
}

func TestSubtreeIDs(t *testing.T) {
	got, err := subtreeIDs(json.RawMessage(nodesFixture), "1:1")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"1:1", "1:2", "1:3", "1:4"} {
		if !got[id] {
			t.Fatalf("missing %s in %v", id, got)
		}
	}
	if len(got) != 4 {
		t.Fatalf("got %v", got)
	}
	gone, err := subtreeIDs(json.RawMessage(`{"nodes":{"7:7":null}}`), "7:7")
	if err != nil || len(gone) != 1 || !gone["7:7"] {
		t.Fatalf("deleted node must yield only its own id, got %v %v", gone, err)
	}
}

func TestFilterKeepsSubtreeAndReplies(t *testing.T) {
	tree, _ := subtreeIDs(json.RawMessage(nodesFixture), "1:1")
	raw, err := filterCommentsByNodes(json.RawMessage(commentsFixture), tree)
	if err != nil {
		t.Fatal(err)
	}
	got := ids(t, raw)
	want := []string{"c1", "c2", "r1"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	var r map[string]json.RawMessage
	json.Unmarshal(raw, &r)
	if _, ok := r["cursor"]; !ok {
		t.Fatal("other response fields must be preserved")
	}
}

func TestFilterEmptyIsNotError(t *testing.T) {
	raw, err := filterCommentsByNodes(json.RawMessage(commentsFixture), map[string]bool{"5:5": true})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(t, raw); len(got) != 0 {
		t.Fatalf("want none, got %v", got)
	}
	if string(raw) == "" || json.Valid(raw) == false {
		t.Fatal("must stay valid JSON")
	}
	raw, err = filterCommentsByNodes(json.RawMessage(`{"comments":[]}`), map[string]bool{"1:1": true})
	if err != nil || len(ids(t, raw)) != 0 {
		t.Fatalf("empty input: %v %s", err, raw)
	}
}

func TestExplicitNodeWinsOverURL(t *testing.T) {
	u := "https://www.figma.com/design/AbC123/x?node-id=979-8634"
	ref, err := parseFigmaRef(u, "", "576-10540")
	if err != nil || ref.FileKey != "AbC123" || ref.NodeID != "576:10540" {
		t.Fatalf("got %+v %v", ref, err)
	}
	ref, _ = parseFigmaRef(u, "", "")
	if ref.NodeID != "979:8634" {
		t.Fatalf("URL node-id must still apply without -n, got %+v", ref)
	}
}
