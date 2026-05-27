package rating

import (
	"testing"
	"time"
)

func TestBuildReplyTree(t *testing.T) {
	now := time.Now().UTC()
	flat := []RatingReply{
		{ReplyID: "r1", ParentReplyID: "", CreatedAt: now},
		{ReplyID: "r2", ParentReplyID: "r1", CreatedAt: now.Add(time.Second)},
		{ReplyID: "r3", ParentReplyID: "r1", CreatedAt: now.Add(2 * time.Second)},
		{ReplyID: "r4", ParentReplyID: "r2", CreatedAt: now.Add(3 * time.Second)},
	}
	tree := BuildReplyTree(flat)
	if len(tree) != 1 {
		t.Fatalf("expected 1 root, got %d", len(tree))
	}
	if tree[0].ReplyID != "r1" {
		t.Fatalf("expected root r1, got %s", tree[0].ReplyID)
	}
	if len(tree[0].Children) != 2 {
		t.Fatalf("expected 2 children under r1, got %d", len(tree[0].Children))
	}
	if tree[0].Children[0].ReplyID != "r2" || len(tree[0].Children[0].Children) != 1 {
		t.Fatalf("expected r2 with one child, got %+v", tree[0].Children[0])
	}
	if tree[0].Children[0].Children[0].ReplyID != "r4" {
		t.Fatalf("expected nested r4, got %s", tree[0].Children[0].Children[0].ReplyID)
	}
}
