package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

type DebugData struct {
	Error string
}

type Resubmit struct {
	MessageID string
	ChainID   string
	TxHash    string
	Back      string
}

func (w *Web) adminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /debugmode", w.html(w.debugPage))
	mux.HandleFunc("POST /admin-api/login", w.login)
	mux.HandleFunc("POST /admin-api/logout", w.logout)
	mux.HandleFunc("POST /admin-api/resubmit", w.resubmit)
}

func (w *Web) debugPage(rw http.ResponseWriter, r *http.Request) error {
	if !w.admin.enabled() {
		return errNotFound
	}
	if w.admin.isAdmin(r) {
		http.Redirect(rw, r, "/", http.StatusSeeOther)
		return nil
	}
	return w.renderDebug(rw, r, http.StatusOK, "")
}

func (w *Web) renderDebug(rw http.ResponseWriter, r *http.Request, status int, msg string) error {
	p := w.page(r, "SODAX Scan", DebugData{Error: msg})
	p.Assets = nil
	p.NoIndex = true
	return w.render(rw, status, "debug", p)
}

func (w *Web) login(rw http.ResponseWriter, r *http.Request) {
	securityHeaders(rw.Header())
	rw.Header().Set("Cache-Control", "no-store")
	jsonMode := isJSONRequest(r)
	fail := func(status int, code, msg string) {
		if jsonMode {
			writeJSON(rw, status, map[string]string{"error": code})
			return
		}
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
		if !w.admin.enabled() {
			http.NotFound(rw, r)
			return
		}
		if err := w.renderDebug(rw, r, status, msg); err != nil {
			log.Printf("render debug: %v", err)
		}
	}
	if !w.admin.sameOrigin(r) {
		fail(http.StatusForbidden, "forbidden", "Request blocked.")
		return
	}
	if !w.admin.logins.allow("login:" + clientIP(r)) {
		fail(http.StatusTooManyRequests, "rate_limited", "Too many attempts. Wait a minute.")
		return
	}
	fields, ok := readAdminFields(r, "password")
	if !ok {
		fail(http.StatusBadRequest, "bad_request", "Something went wrong. Try again.")
		return
	}
	if !w.admin.checkPassword(fields["password"]) {
		fail(http.StatusUnauthorized, "unauthorized", "Incorrect password.")
		return
	}
	w.admin.setCookie(rw, w.admin.makeToken(), int(adminTTL.Seconds()))
	if jsonMode {
		writeJSON(rw, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	http.Redirect(rw, r, "/", http.StatusSeeOther)
}

func (w *Web) logout(rw http.ResponseWriter, r *http.Request) {
	securityHeaders(rw.Header())
	rw.Header().Set("Cache-Control", "no-store")
	if !w.admin.sameOrigin(r) {
		writeJSON(rw, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return
	}
	w.admin.setCookie(rw, "", -1)
	if isJSONRequest(r) {
		writeJSON(rw, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	http.Redirect(rw, r, "/", http.StatusSeeOther)
}

func (w *Web) resubmit(rw http.ResponseWriter, r *http.Request) {
	securityHeaders(rw.Header())
	rw.Header().Set("Cache-Control", "no-store")
	if !w.admin.sameOrigin(r) {
		writeJSON(rw, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return
	}
	if !w.admin.isAdmin(r) {
		writeJSON(rw, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	if !w.admin.resubmits.allow("resubmit:" + clientIP(r)) {
		writeJSON(rw, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
		return
	}
	fields, ok := readAdminFields(r, "chain_id", "tx_hash", "back")
	if !ok || !validResubmit(fields["chain_id"], fields["tx_hash"]) {
		writeJSON(rw, http.StatusBadRequest, map[string]string{"error": "bad_request"})
		return
	}
	result, err := w.admin.submitTx(fields["chain_id"], fields["tx_hash"])
	if err != nil {
		log.Printf("resubmit relay: %v", err)
		writeJSON(rw, http.StatusBadGateway, map[string]any{"ok": false, "error": "relay_unreachable"})
		return
	}
	if !isJSONRequest(r) {
		http.Redirect(rw, r, safeBack(fields["back"]), http.StatusSeeOther)
		return
	}
	status := http.StatusOK
	if !result.OK {
		status = http.StatusBadGateway
	}
	rw.Header().Set("Content-Type", "application/json; charset=utf-8")
	rw.WriteHeader(status)
	json.NewEncoder(rw).Encode(result)
}

func (w *Web) resubmitFor(r *http.Request, row Row, back string) *Resubmit {
	if !w.admin.isAdmin(r) || !strings.EqualFold(field(row, "status"), "pending") {
		return nil
	}
	chain, hash := field(row, "src_network"), field(row, "src_tx_hash")
	if chain == "" || hash == "" {
		return nil
	}
	return &Resubmit{MessageID: field(row, "id"), ChainID: chain, TxHash: hash, Back: back}
}
