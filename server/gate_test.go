package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDBGateKeepsASeatForLightQueries(t *testing.T) {
	g := newDBGate(4, 20*time.Millisecond)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if _, err := g.enter(ctx, true); err != nil {
			t.Fatalf("heavy %d: %v", i, err)
		}
	}
	if _, err := g.enter(ctx, true); !errors.Is(err, errBusy) {
		t.Fatalf("4th heavy: got %v, want errBusy", err)
	}
	leave, err := g.enter(ctx, false)
	if err != nil {
		t.Fatalf("light query blocked by heavy load: %v", err)
	}
	if _, err := g.enter(ctx, false); !errors.Is(err, errBusy) {
		t.Fatalf("5th query: got %v, want errBusy", err)
	}
	leave()
	if _, err := g.enter(ctx, false); err != nil {
		t.Fatalf("seat not released: %v", err)
	}
}

func TestPageCacheHeader(t *testing.T) {
	w := adminWeb(t, "")
	ok := func(rw http.ResponseWriter, r *http.Request) error { return nil }
	fail := func(rw http.ResponseWriter, r *http.Request) error { return errBusy }

	rec := httptest.NewRecorder()
	w.html(w.shared(5, ok))(rec, httptest.NewRequest("GET", "/", nil))
	if got := rec.Header().Get(pageCacheHeader); got != "5" {
		t.Errorf("public page: %s = %q, want 5", pageCacheHeader, got)
	}

	rec = httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: adminCookie, Value: w.admin.makeToken()})
	w.html(w.shared(5, ok))(rec, req)
	if got := rec.Header().Get(pageCacheHeader); got != "" {
		t.Errorf("admin page must never be shared, got %s = %q", pageCacheHeader, got)
	}

	rec = httptest.NewRecorder()
	w.html(w.shared(5, fail))(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusServiceUnavailable || rec.Header().Get(pageCacheHeader) != "" {
		t.Errorf("busy: status %d, %s = %q", rec.Code, pageCacheHeader, rec.Header().Get(pageCacheHeader))
	}
}
