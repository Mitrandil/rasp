//go:build integration

package main

import (
	"context"
	"testing"
	"time"
)

// TestLiveSearch is a smoke test against the real API. It is excluded from the
// default `go test ./...` run and must be enabled explicitly:
//
//	go test -tags=integration ./...
func TestLiveSearch(t *testing.T) {
	c := NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	results, err := c.Search(ctx, "", "group")
	if err != nil {
		t.Fatalf("live search: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("live search returned no groups")
	}
	for _, r := range results {
		if r.Type != "group" {
			t.Fatalf("unexpected result type %q", r.Type)
		}
	}
}
