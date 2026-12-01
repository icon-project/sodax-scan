package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	adminCookie      = "sodax_debug"
	adminTTL         = 7 * 24 * time.Hour
	defaultRelayURL  = "https://xcall-relay.nw.iconblockchain.xyz/"
	relayBodyLimit   = 64 << 10
	maxResubmitHash  = 200
	maxAdminFormBody = 4 << 10
)

var chainIDPattern = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

type Admin struct {
	secret    string
	relayURL  string
	client    *http.Client
	origins   []string
	now       func() time.Time
	logins    *rateLimiter
	resubmits *rateLimiter
}

func newAdmin(secret, relayURL string, origins []string) *Admin {
	if relayURL == "" {
		relayURL = defaultRelayURL
	}
	return &Admin{
		secret:    secret,
		relayURL:  relayURL,
		client:    &http.Client{Timeout: 15 * time.Second},
		origins:   origins,
		now:       time.Now,
		logins:    newRateLimiter(5, time.Minute),
		resubmits: newRateLimiter(20, time.Minute),
	}
}

func adminFromEnv(siteURLs ...string) *Admin {
	origins := append([]string{}, siteURLs...)
	if extra := os.Getenv("ADMIN_ORIGINS"); extra != "" {
		origins = append(origins, strings.Split(extra, ";")...)
	}
	return newAdmin(os.Getenv("ADMIN_SECRET"), os.Getenv("RELAY_URL"), origins)
}

func (a *Admin) enabled() bool { return a != nil && a.secret != "" }

func (a *Admin) sign(value string) string {
	mac := hmac.New(sha256.New, []byte(a.secret))
	mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (a *Admin) makeToken() string {
	exp := strconv.FormatInt(a.now().Add(adminTTL).UnixMilli(), 10)
	return exp + "." + a.sign(exp)
}

func (a *Admin) verifyToken(token string) bool {
	if !a.enabled() {
		return false
	}
	exp, sig, ok := strings.Cut(token, ".")
	if !ok || exp == "" {
		return false
	}
	if !hmac.Equal([]byte(sig), []byte(a.sign(exp))) {
		return false
	}
	ms, err := strconv.ParseInt(exp, 10, 64)
	return err == nil && a.now().UnixMilli() < ms
}

func (a *Admin) checkPassword(pw string) bool {
	if !a.enabled() || pw == "" {
		return false
	}
	got := sha256.Sum256([]byte(pw))
	want := sha256.Sum256([]byte(a.secret))
	return subtle.ConstantTimeCompare(got[:], want[:]) == 1
}

func (a *Admin) isAdmin(r *http.Request) bool {
	if !a.enabled() {
		return false
	}
	c, err := r.Cookie(adminCookie)
	return err == nil && a.verifyToken(c.Value)
}

func (a *Admin) setCookie(rw http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(rw, &http.Cookie{
		Name:     adminCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}

func (a *Admin) sameOrigin(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin":
		return true
	case "cross-site", "same-site":
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) || strings.EqualFold(u.Host, r.Header.Get("X-Forwarded-Host")) {
		return true
	}
	for _, o := range a.origins {
		if ou, err := url.Parse(strings.TrimSpace(o)); err == nil && ou.Host != "" && strings.EqualFold(ou.Host, u.Host) && ou.Scheme == u.Scheme {
			return true
		}
	}
	return false
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		hops := strings.Split(fwd, ",")
		if ip := strings.TrimSpace(hops[len(hops)-1]); ip != "" {
			return ip
		}
	}
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

type rateLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	now     func() time.Time
	buckets map[string]*rateBucket
}

type rateBucket struct {
	count int
	reset time.Time
}

func newRateLimiter(max int, window time.Duration) *rateLimiter {
	return &rateLimiter{max: max, window: window, now: time.Now, buckets: map[string]*rateBucket{}}
}

func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.buckets) > 10000 {
		for k, b := range l.buckets {
			if now.After(b.reset) {
				delete(l.buckets, k)
			}
		}
	}
	b, ok := l.buckets[key]
	if !ok || now.After(b.reset) {
		l.buckets[key] = &rateBucket{count: 1, reset: now.Add(l.window)}
		return true
	}
	if b.count >= l.max {
		return false
	}
	b.count++
	return true
}

func isJSONRequest(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}

func readAdminFields(r *http.Request, names ...string) (map[string]string, bool) {
	r.Body = http.MaxBytesReader(nil, r.Body, maxAdminFormBody)
	out := make(map[string]string, len(names))
	if isJSONRequest(r) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, false
		}
		for _, n := range names {
			switch v := body[n].(type) {
			case string:
				out[n] = v
			case float64:
				out[n] = strconv.FormatFloat(v, 'f', -1, 64)
			}
		}
		return out, true
	}
	if err := r.ParseForm(); err != nil {
		return nil, false
	}
	for _, n := range names {
		out[n] = r.PostForm.Get(n)
	}
	return out, true
}

func validResubmit(chainID, txHash string) bool {
	return chainID != "" && chainIDPattern.MatchString(chainID) && txHash != "" && len(txHash) <= maxResubmitHash
}

type relayResult struct {
	OK     bool   `json:"ok"`
	Status int    `json:"status"`
	Body   string `json:"body"`
}

func (a *Admin) submitTx(chainID, txHash string) (relayResult, error) {
	payload, _ := json.Marshal(map[string]any{
		"action": "submit",
		"params": map[string]string{"chain_id": chainID, "tx_hash": txHash},
	})
	resp, err := a.client.Post(a.relayURL, "application/json", bytes.NewReader(payload))
	if err != nil {
		return relayResult{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, relayBodyLimit))
	return relayResult{OK: resp.StatusCode >= 200 && resp.StatusCode < 300, Status: resp.StatusCode, Body: string(body)}, nil
}

func safeBack(back string) string {
	if strings.HasPrefix(back, "/") && !strings.HasPrefix(back, "//") && !strings.Contains(back, `\`) {
		return back
	}
	return "/"
}
