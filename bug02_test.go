package metrictree_test

import (
	"context"
	"testing"
)

func TestBug02_ListNodesIsolate(t *testing.T) {
	tr := newTree(t)
	ctx := context.Background()
	if err := tr.Attach(ctx, "/svc/a", "/", map[string]float64{"requests": 1}); err != nil {
		t.Fatal(err)
	}
	nodes := tr.ListNodes()
	for i := range nodes {
		if nodes[i].Path == "/svc/a" {
			nodes[i].Path = "/mutated"
			break
		}
	}
	nodes2 := tr.ListNodes()
	for _, n := range nodes2 {
		if n.Path == "/mutated" {
			t.Fatal("list alias")
		}
	}
}
