package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const maxPageSize = 1000

type API struct {
	cfg   Config
	store *Store
}

func (a *API) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api", a.cors(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "running"})
	}))
	mux.HandleFunc("GET /api/messages", a.cors(a.messages))
	mux.HandleFunc("GET /api/messages/{id}", a.cors(a.messageByID))
	mux.HandleFunc("GET /api/search", a.cors(a.search))
	mux.HandleFunc("GET /api/statistics/total_messages", a.cors(a.totalMessages))
}

func (a *API) meta() map[string]any {
	return map[string]any{"urls": map[string]any{"tx": a.cfg.TxURLs}}
}

func (a *API) messages(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	skip := intParam(q.Get("skip"), 0)
	limit := min(intParam(q.Get("limit"), 10), maxPageSize)
	page, err := a.store.Messages(r.Context(), skip, limit, filterFromQuery(q.Get))
	if err != nil {
		writeError(w, err)
		return
	}
	meta := a.meta()
	meta["pagination"] = page.Pagination
	meta["time"] = time.Now().Unix()
	writeJSON(w, http.StatusOK, map[string]any{"data": page.Rows, "meta": meta})
}

func (a *API) messageByID(w http.ResponseWriter, r *http.Request) {
	rows, err := a.store.MessageByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": rows, "meta": a.meta()})
}

func (a *API) search(w http.ResponseWriter, r *http.Request) {
	value := r.URL.Query().Get("value")
	if value == "" {
		value = "0"
	}
	rows, err := a.store.Search(r.Context(), value)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": rows, "meta": a.meta()})
}

func (a *API) totalMessages(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := Filter{
		Status:        q.Get("status"),
		SrcNetwork:    q.Get("src_networks"),
		DestNetwork:   q.Get("dest_networks"),
		SrcAddress:    q.Get("src_address"),
		DestAddress:   q.Get("dest_address"),
		FromTimestamp: q.Get("from_timestamp"),
		ToTimestamp:   q.Get("to_timestamp"),
	}
	data, err := a.store.TotalMessages(r.Context(), f)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func filterFromQuery(get func(string) string) Filter {
	return Filter{
		Status:        get("status"),
		SrcNetwork:    get("src_network"),
		DestNetwork:   get("dest_network"),
		SrcAddress:    get("src_address"),
		DestAddress:   get("dest_address"),
		FromTimestamp: get("from_timestamp"),
		ToTimestamp:   get("to_timestamp"),
		ActionType:    get("action_type"),
		IntentTxHash:  get("intent_tx_hash"),
		Kind:          get("kind"),
	}
}

func (a *API) cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && a.originAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
		next(w, r)
	}
}

func (a *API) originAllowed(origin string) bool {
	if slices.Contains(a.cfg.AllowOrigins, origin) {
		return true
	}
	for _, o := range a.cfg.AllowOrigins {
		if !strings.Contains(o, "*") {
			continue
		}
		if re, err := regexp.Compile(o); err == nil && re.MatchString(origin) {
			return true
		}
	}
	return false
}

func intParam(s string, fallback int) int {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

func writeError(w http.ResponseWriter, err error) {
	if errors.Is(err, errBusy) {
		w.Header().Set("Retry-After", "2")
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
		return
	}
	log.Printf("api error: %v", err)
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}
