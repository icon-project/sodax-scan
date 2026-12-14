package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func testAdmin(relayURL string) *Admin {
	a := newAdmin("hunter2", relayURL, []string{"https://sodaxscan.com"})
	a.now = func() time.Time { return fixedNow }
	return a
}

func adminWeb(t *testing.T, relayURL string) *Web {
	t.Helper()
	w := testWeb(t)
	w.admin = testAdmin(relayURL)
	return w
}

func serve(w *Web, req *http.Request) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	w.routes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestAdminTokenRoundTrip(t *testing.T) {
	a := testAdmin("")
	tok := a.makeToken()
	if !a.verifyToken(tok) {
		t.Fatal("fresh token rejected")
	}
	exp, sig, _ := strings.Cut(tok, ".")
	if a.verifyToken(exp + "1." + sig) {
		t.Fatal("tampered expiry accepted")
	}
	if a.verifyToken(exp + "." + sig + "x") {
		t.Fatal("tampered signature accepted")
	}
	if a.verifyToken("") || a.verifyToken("nodot") || a.verifyToken(".sig") {
		t.Fatal("malformed token accepted")
	}
	a.now = func() time.Time { return fixedNow.Add(adminTTL + time.Second) }
	if a.verifyToken(tok) {
		t.Fatal("expired token accepted")
	}
	other := newAdmin("different", "", nil)
	other.now = func() time.Time { return fixedNow }
	if other.verifyToken(tok) {
		t.Fatal("token from another secret accepted")
	}
}

func TestAdminPassword(t *testing.T) {
	a := testAdmin("")
	if !a.checkPassword("hunter2") {
		t.Fatal("correct password rejected")
	}
	for _, pw := range []string{"", "hunter", "hunter22", "HUNTER2"} {
		if a.checkPassword(pw) {
			t.Fatalf("accepted %q", pw)
		}
	}
	disabled := newAdmin("", "", nil)
	if disabled.checkPassword("") || disabled.checkPassword("x") || disabled.verifyToken(a.makeToken()) {
		t.Fatal("disabled admin accepted credentials")
	}
}

func TestRateLimiter(t *testing.T) {
	now := fixedNow
	l := newRateLimiter(2, time.Minute)
	l.now = func() time.Time { return now }
	if !l.allow("a") || !l.allow("a") || l.allow("a") {
		t.Fatal("limit not enforced")
	}
	if !l.allow("b") {
		t.Fatal("keys not independent")
	}
	now = now.Add(time.Minute + time.Second)
	if !l.allow("a") {
		t.Fatal("window did not reset")
	}
}

func TestValidResubmit(t *testing.T) {
	cases := []struct {
		chain, hash string
		ok          bool
	}{
		{"146", "0xabc", true},
		{"sonic1", "5PafFiBnKSukh813Gkgyb4HDLgthmhsJA7KhVDbxfdCL", true},
		{"", "0xabc", false},
		{"14-6", "0xabc", false},
		{"146", "", false},
		{"146", strings.Repeat("a", 201), false},
	}
	for _, c := range cases {
		if got := validResubmit(c.chain, c.hash); got != c.ok {
			t.Errorf("validResubmit(%q, %q) = %v", c.chain, c.hash, got)
		}
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.5:1234"
	if got := clientIP(r); got != "10.0.0.5" {
		t.Fatalf("remote addr: %q", got)
	}
	r.Header.Set("X-Real-IP", "2.2.2.2")
	if got := clientIP(r); got != "2.2.2.2" {
		t.Fatalf("x-real-ip: %q", got)
	}
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 1.1.1.1")
	if got := clientIP(r); got != "1.1.1.1" {
		t.Fatalf("x-forwarded-for: %q", got)
	}
}

func TestLoginSetsCookie(t *testing.T) {
	w := adminWeb(t, "")
	req := httptest.NewRequest("POST", "/admin-api/login", strings.NewReader(url.Values{"password": {"hunter2"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := serve(w, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("status %d location %q", rec.Code, rec.Header().Get("Location"))
	}
	c := rec.Result().Cookies()
	if len(c) != 1 || c[0].Name != adminCookie || !c[0].HttpOnly || !c[0].Secure || c[0].SameSite != http.SameSiteStrictMode || c[0].Path != "/" {
		t.Fatalf("cookie %+v", c)
	}
	if !w.admin.verifyToken(c[0].Value) {
		t.Fatal("issued token does not verify")
	}

	bad := httptest.NewRequest("POST", "/admin-api/login", strings.NewReader(`{"password":"nope"}`))
	bad.Header.Set("Content-Type", "application/json")
	rec = serve(w, bad)
	if rec.Code != http.StatusUnauthorized || len(rec.Result().Cookies()) != 0 {
		t.Fatalf("wrong password: status %d cookies %d", rec.Code, len(rec.Result().Cookies()))
	}
}

func TestLoginRateLimited(t *testing.T) {
	w := adminWeb(t, "")
	var code int
	for range 6 {
		req := httptest.NewRequest("POST", "/admin-api/login", strings.NewReader(`{"password":"nope"}`))
		req.Header.Set("Content-Type", "application/json")
		code = serve(w, req).Code
	}
	if code != http.StatusTooManyRequests {
		t.Fatalf("sixth attempt status %d", code)
	}
}

func TestResubmitRequiresCookie(t *testing.T) {
	w := adminWeb(t, "")
	req := httptest.NewRequest("POST", "/admin-api/resubmit", strings.NewReader(`{"chain_id":"146","tx_hash":"0xabc"}`))
	req.Header.Set("Content-Type", "application/json")
	if rec := serve(w, req); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestAdminPostsRejectCrossOrigin(t *testing.T) {
	w := adminWeb(t, "")
	for _, path := range []string{"/admin-api/login", "/admin-api/logout", "/admin-api/resubmit"} {
		req := httptest.NewRequest("POST", path, strings.NewReader(`{"password":"hunter2"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://evil.example")
		req.AddCookie(&http.Cookie{Name: adminCookie, Value: w.admin.makeToken()})
		if rec := serve(w, req); rec.Code != http.StatusForbidden {
			t.Errorf("%s: status %d", path, rec.Code)
		}
	}
	req := httptest.NewRequest("POST", "/admin-api/login", strings.NewReader(`{"password":"hunter2"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	if rec := serve(w, req); rec.Code != http.StatusForbidden {
		t.Errorf("sec-fetch-site cross-site: status %d", rec.Code)
	}
	ok := httptest.NewRequest("POST", "/admin-api/login", strings.NewReader(`{"password":"hunter2"}`))
	ok.Header.Set("Content-Type", "application/json")
	ok.Header.Set("Origin", "https://sodaxscan.com")
	if rec := serve(w, ok); rec.Code != http.StatusOK {
		t.Errorf("configured origin: status %d", rec.Code)
	}
}

func TestResubmitCallsRelay(t *testing.T) {
	var got map[string]any
	relay := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &got)
		rw.Write([]byte("queued"))
	}))
	defer relay.Close()
	w := adminWeb(t, relay.URL)

	req := httptest.NewRequest("POST", "/admin-api/resubmit", strings.NewReader(`{"chain_id":"146","tx_hash":"0xabc"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: adminCookie, Value: w.admin.makeToken()})
	rec := serve(w, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body)
	}
	var res relayResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || !res.OK || res.Status != 200 || res.Body != "queued" {
		t.Fatalf("result %+v err %v", res, err)
	}
	params, _ := got["params"].(map[string]any)
	if got["action"] != "submit" || params["chain_id"] != "146" || params["tx_hash"] != "0xabc" {
		t.Fatalf("relay payload %v", got)
	}

	bad := httptest.NewRequest("POST", "/admin-api/resubmit", strings.NewReader(`{"chain_id":"1-4","tx_hash":"0xabc"}`))
	bad.Header.Set("Content-Type", "application/json")
	bad.AddCookie(&http.Cookie{Name: adminCookie, Value: w.admin.makeToken()})
	if rec := serve(w, bad); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid chain: status %d", rec.Code)
	}

	form := httptest.NewRequest("POST", "/admin-api/resubmit", strings.NewReader(url.Values{"chain_id": {"146"}, "tx_hash": {"0xabc"}, "back": {"//evil.example"}}.Encode()))
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	form.AddCookie(&http.Cookie{Name: adminCookie, Value: w.admin.makeToken()})
	if rec := serve(w, form); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("form post: status %d location %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestResubmitRelayDown(t *testing.T) {
	relay := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	relay.Close()
	w := adminWeb(t, relay.URL)
	req := httptest.NewRequest("POST", "/admin-api/resubmit", strings.NewReader(`{"chain_id":"146","tx_hash":"0xabc"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: adminCookie, Value: w.admin.makeToken()})
	if rec := serve(w, req); rec.Code != http.StatusBadGateway {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestDebugModeDisabledWithoutSecret(t *testing.T) {
	w := testWeb(t)
	w.admin = newAdmin("", "", nil)
	if rec := serve(w, httptest.NewRequest("GET", "/debugmode", nil)); rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestDebugPageAndAdminBar(t *testing.T) {
	w := adminWeb(t, "")
	rec := serve(w, httptest.NewRequest("GET", "/debugmode", nil))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `action="/admin-api/login"`) || !strings.Contains(body, `name="robots" content="noindex, nofollow"`) {
		t.Fatalf("login page: status %d", rec.Code)
	}
	if strings.Contains(body, "Debug mode active") {
		t.Fatal("admin bar shown to visitor")
	}

	req := httptest.NewRequest("GET", "/debugmode", nil)
	req.AddCookie(&http.Cookie{Name: adminCookie, Value: w.admin.makeToken()})
	if rec := serve(w, req); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("admin on /debugmode: status %d", rec.Code)
	}

	req = httptest.NewRequest("GET", "/nope", nil)
	req.AddCookie(&http.Cookie{Name: adminCookie, Value: w.admin.makeToken()})
	rec = serve(w, req)
	if !strings.Contains(rec.Body.String(), "Debug mode active") || !strings.Contains(rec.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("admin bar missing or cacheable: %q", rec.Header().Get("Cache-Control"))
	}
}

func TestResubmitBannerOnlyForPendingAdmin(t *testing.T) {
	w := adminWeb(t, "")
	pending := Row{"id": "77", "sn": "5", "status": "pending", "src_network": "146", "src_tx_hash": "0xpending", "created_at": int32(1786840000)}
	admin := httptest.NewRequest("GET", "/messages/77", nil)
	admin.AddCookie(&http.Cookie{Name: adminCookie, Value: w.admin.makeToken()})
	r := w.resubmitFor(admin, pending, "/messages/77")
	if r == nil || r.ChainID != "146" || r.TxHash != "0xpending" || r.MessageID != "77" {
		t.Fatalf("resubmit %+v", r)
	}
	if w.resubmitFor(httptest.NewRequest("GET", "/messages/77", nil), pending, "/") != nil {
		t.Fatal("banner for visitor")
	}
	done := Row{"id": "78", "status": "executed", "src_network": "146", "src_tx_hash": "0xdone"}
	if w.resubmitFor(admin, done, "/") != nil {
		t.Fatal("banner for executed message")
	}

	d := w.view.detail(pending, "")
	d.Resubmit = r
	var sb strings.Builder
	if err := w.pages["detail"].ExecuteTemplate(&sb, "messageDetail", d); err != nil {
		t.Fatal(err)
	}
	html := sb.String()
	for _, want := range []string{`data-resubmit`, `data-message-id="77"`, `action="/admin-api/resubmit"`, `value="0xpending"`, `data-resubmit-feedback`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(html, "style=") {
		t.Error("inline style in admin markup")
	}
}
