package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResolveTycoonBase(t *testing.T) {
	cases := map[string]string{
		"https://tycoon.sodaxscan.com":    "https://tycoon.sodaxscan.com",
		" https://tycoon.example.com/// ": "https://tycoon.example.com",
		"http://localhost:5173":           "http://localhost:5173",
		"":                                "",
		"javascript:alert(1)":             "",
		"/relative":                       "",
		"tycoon.sodaxscan.com":            "",
		"https://x.com/?a=1":              "",
	}
	for raw, want := range cases {
		if got := resolveTycoonBase(raw); got != want {
			t.Errorf("resolveTycoonBase(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestTycoonBaseFromEnv(t *testing.T) {
	t.Setenv("TYCOON_URL", "")
	if got := tycoonBaseFromEnv(); got != "" {
		t.Errorf("empty TYCOON_URL must turn Tycoon off, got %q", got)
	}
	t.Setenv("TYCOON_URL", "https://t.example.com/")
	if got := tycoonBaseFromEnv(); got != "https://t.example.com" {
		t.Errorf("got %q", got)
	}
}

func TestTycoonURLs(t *testing.T) {
	base := "https://tycoon.sodaxscan.com"
	if got := tycoonHome(base); got != base+"/" {
		t.Errorf("home %q", got)
	}
	if got := tycoonReplay(base, "42"); got != base+"/replay/msg-42" {
		t.Errorf("replay %q", got)
	}
	for _, id := range []string{"", "0", "042", "-1", "1a", "1/../x"} {
		if got := tycoonReplay(base, id); got != "" {
			t.Errorf("replay(%q) = %q, want none", id, got)
		}
	}
	if tycoonHome("") != "" || tycoonReplay("", "1") != "" {
		t.Error("kill switch must hide both links")
	}
}

func TestTycoonRender(t *testing.T) {
	w := testWeb(t)
	d := w.view.detail(depositSweepComplete, "")
	page := Page{Title: "t", Year: 2026, TycoonURL: "https://tycoon.sodaxscan.com/", Content: DetailData{Detail: d, TycoonReplay: tycoonReplay("https://tycoon.sodaxscan.com", d.ID)}}
	html := renderLayout(t, w, "detail", page)
	for _, want := range []string{`class="tp-seg tp-link" href="https://tycoon.sodaxscan.com/"`, `class="tp-root tp-has-link"`, `href="https://tycoon.sodaxscan.com/replay/msg-1"`, "Watch it in Tycoon mode"} {
		if !strings.Contains(html, want) {
			t.Errorf("detail missing %q", want)
		}
	}
	if strings.Contains(html, "style=") {
		t.Error("inline style attributes break the CSP")
	}

	off := renderLayout(t, w, "detail", Page{Title: "t", Year: 2026, Content: DetailData{Detail: d}})
	if strings.Contains(off, "tycoon") || strings.Contains(off, "tp-has-link") {
		t.Error("kill switch should render no Tycoon markup")
	}
}

func renderLayout(t *testing.T, w *Web, name string, page Page) string {
	t.Helper()
	rec := httptest.NewRecorder()
	if err := w.render(rec, http.StatusOK, name, page); err != nil {
		t.Fatalf("render %s: %v", name, err)
	}
	return rec.Body.String()
}
