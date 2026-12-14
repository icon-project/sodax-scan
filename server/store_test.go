package main

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFilterWhereNumbersPlaceholders(t *testing.T) {
	conds, vals, err := Filter{Status: "executed", SrcNetwork: "1,146", ToTimestamp: "100", Kind: "mpc"}.where()
	if err != nil {
		t.Fatal(err)
	}
	if len(vals) != 3 {
		t.Fatalf("vals = %v", vals)
	}
	joined := strings.Join(conds, " AND ")
	for _, want := range []string{"LOWER(status) = LOWER($1)", "string_to_array($2,',')", "created_at <= $3", "rollback_block_timestamp <= $3", kindConditions["mpc"]} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %s", want, joined)
		}
	}
}

func TestFilterWhereRejectsUnknownKind(t *testing.T) {
	if _, _, err := (Filter{Kind: "nope"}).where(); err == nil {
		t.Fatal("expected error")
	}
}

func TestCountCacheSharesInFlightAndDropsErrors(t *testing.T) {
	c := newCountCache(time.Minute, 2)
	var calls atomic.Int32
	release := make(chan struct{})
	load := func() ([]Row, error) {
		calls.Add(1)
		<-release
		return []Row{{"count": "7"}}, nil
	}
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() { defer wg.Done(); c.get("k", load) }()
	}
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("loads = %d, want 1", calls.Load())
	}

	fail := func() ([]Row, error) { return nil, errors.New("boom") }
	if _, err := c.get("bad", fail); err == nil {
		t.Fatal("expected error")
	}
	if _, ok := c.entries["bad"]; ok {
		t.Fatal("failed entry was cached")
	}

	c.get("a", load)
	c.get("b", load)
	if len(c.entries) > 2 {
		t.Fatalf("cache grew to %d", len(c.entries))
	}
}
