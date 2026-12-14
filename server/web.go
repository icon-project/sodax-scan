package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"html/template"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

const (
	siblingPollWindow = 5 * time.Minute
	maxListRows       = 10000
)

var (
	indexSizes = []int{10, 20, 50, 100, 200}
	feedSizes  = []int{10, 20, 50, 100}
)

type View struct {
	nets   *Networks
	txURLs map[string]string
	now    func() time.Time
}

type Web struct {
	cfg        Config
	store      *Store
	view       *View
	pages      map[string]*template.Template
	ticker     *Ticker
	static     fs.FS
	versions   map[string]string
	testnetURL string
	mainnetURL string
	admin      *Admin
	tokens     *filterTokens
	tycoon     string
}

func newWeb(cfg Config, store *Store) (*Web, error) {
	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	w := &Web{
		cfg:        cfg,
		store:      store,
		view:       &View{nets: newNetworks(cfg.Networks), txURLs: cfg.TxURLs, now: time.Now},
		ticker:     newTicker(),
		static:     static,
		versions:   map[string]string{},
		testnetURL: envOr("TESTNET_APP_URL", "https://testnet.sodaxscan.com"),
		mainnetURL: envOr("MAINNET_APP_URL", "https://sodaxscan.com"),
		tokens:     newFilterTokens(),
		tycoon:     tycoonBaseFromEnv(),
	}
	w.admin = adminFromEnv(w.mainnetURL, w.testnetURL)
	for _, name := range []string{"app.css", "app.js"} {
		b, err := fs.ReadFile(static, name)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(b)
		w.versions[name] = "/static/" + name + "?v=" + hex.EncodeToString(sum[:6])
	}
	if w.pages, err = parsePages(w.funcs()); err != nil {
		return nil, err
	}
	return w, nil
}

func parsePages(funcs template.FuncMap) (map[string]*template.Template, error) {
	base, err := template.New("").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/partials.html")
	if err != nil {
		return nil, err
	}
	pages := map[string]*template.Template{}
	for _, name := range []string{"index", "messages", "detail", "search", "notfound", "debug"} {
		t, err := template.Must(base.Clone()).ParseFS(templateFS, "templates/"+name+".html")
		if err != nil {
			return nil, err
		}
		pages[name] = t
	}
	return pages, nil
}

func (w *Web) funcs() template.FuncMap {
	return template.FuncMap{
		"dict": func(kv ...any) map[string]any {
			m := make(map[string]any, len(kv)/2)
			for i := 0; i+1 < len(kv); i += 2 {
				m[kv[i].(string)] = kv[i+1]
			}
			return m
		},
		"statusPill": statusPill,
		"asset":      func(name string) string { return w.versions[name] },
	}
}

func (w *Web) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", w.html(w.shared(listCacheSeconds, w.index)))
	mux.HandleFunc("GET /messages", w.html(w.shared(listCacheSeconds, w.feed)))
	mux.HandleFunc("GET /messages/{$}", w.html(w.shared(listCacheSeconds, w.feed)))
	mux.HandleFunc("GET /messages/search", w.html(w.shared(listCacheSeconds, w.search)))
	mux.HandleFunc("GET /messages/{id}", w.html(w.shared(listCacheSeconds, w.message)))
	mux.HandleFunc("GET /fragments/messages", w.html(w.shared(listCacheSeconds, w.liveFragment)))
	mux.HandleFunc("GET /fragments/siblings", w.html(w.shared(listCacheSeconds, w.siblingsFragment)))
	w.adminRoutes(mux)
	mux.Handle("GET /static/", w.staticFiles(http.StripPrefix("/static/", http.FileServerFS(w.static))))
	mux.Handle("GET /images/", w.staticFiles(http.FileServerFS(w.static)))
	mux.Handle("GET /favicon.ico", w.staticFiles(http.FileServerFS(w.static)))
	mux.Handle("GET /robots.txt", w.staticFiles(http.FileServerFS(w.static)))
	mux.HandleFunc("/", w.html(func(rw http.ResponseWriter, r *http.Request) error { return errNotFound }))
}

var errNotFound = errors.New("not found")

const (
	pageCacheHeader      = "X-Accel-Expires"
	listCacheSeconds     = 5
	finishedCacheSeconds = 600
)

func (w *Web) shared(seconds int, h func(http.ResponseWriter, *http.Request) error) func(http.ResponseWriter, *http.Request) error {
	return func(rw http.ResponseWriter, r *http.Request) error {
		if !w.admin.isAdmin(r) {
			rw.Header().Set(pageCacheHeader, strconv.Itoa(seconds))
		}
		return h(rw, r)
	}
}

const contentSecurityPolicy = "default-src 'self'; " +
	"img-src 'self' data: https://assets.coingecko.com https://coin-images.coingecko.com; " +
	"style-src 'self' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; " +
	"script-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

func securityHeaders(h http.Header) {
	h.Set("Content-Security-Policy", contentSecurityPolicy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("X-Frame-Options", "DENY")
}

func (w *Web) staticFiles(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		securityHeaders(rw.Header())
		if r.URL.Query().Get("v") != "" {
			rw.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			rw.Header().Set("Cache-Control", "public, max-age=3600")
		}
		next.ServeHTTP(rw, r)
	})
}

func (w *Web) html(h func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		securityHeaders(rw.Header())
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
		if w.admin.isAdmin(r) {
			rw.Header().Set("Cache-Control", "private, no-store")
		}
		err := h(rw, r)
		if err == nil {
			return
		}
		rw.Header().Del(pageCacheHeader)
		status := http.StatusInternalServerError
		if errors.Is(err, errNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, errBusy) {
			status = http.StatusServiceUnavailable
			rw.Header().Set("Retry-After", "2")
		} else {
			log.Printf("web %s: %v", r.URL.Path, err)
		}
		if strings.HasPrefix(r.URL.Path, "/fragments/") {
			rw.WriteHeader(status)
			return
		}
		title := "Page not found · SODAX Scan"
		if status == http.StatusServiceUnavailable {
			title = "Busy, try again in a moment · SODAX Scan"
		} else if status != http.StatusNotFound {
			title = "Something went wrong · SODAX Scan"
		}
		if err := w.render(rw, status, "notfound", w.page(r, title, status)); err != nil {
			log.Printf("render error page: %v", err)
		}
	}
}

type Page struct {
	Title      string
	Assets     []TickerItem
	TestnetURL string
	MainnetURL string
	Year       int
	Admin      bool
	NoIndex    bool
	TycoonURL  string
	Content    any
}

func (w *Web) page(r *http.Request, title string, content any) Page {
	return Page{
		Title:      title,
		Assets:     w.ticker.Items(),
		TestnetURL: w.testnetURL,
		MainnetURL: w.mainnetURL,
		Year:       w.view.now().Year(),
		Admin:      w.admin.isAdmin(r),
		TycoonURL:  tycoonHome(w.tycoon),
		Content:    content,
	}
}

func (w *Web) render(rw http.ResponseWriter, status int, name string, data any) error {
	return w.execute(rw, status, w.pages[name], "layout", data)
}

func (w *Web) execute(rw http.ResponseWriter, status int, t *template.Template, block string, data any) error {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, block, data); err != nil {
		return err
	}
	rw.WriteHeader(status)
	_, err := buf.WriteTo(rw)
	return err
}

const defaultTitle = "SODAX Scan · Fast and reliable message tracking"

type FilterState struct {
	Kind, Status, Src, Dst, Action string
	Page, Size                     int
	Token                          string
}

func parseFilters(q url.Values, sizes []int) FilterState {
	joined := func(k string) string { return strings.Join(q[k], ",") }
	f := FilterState{
		Kind:   q.Get("kind"),
		Status: strings.ToLower(q.Get("status")),
		Src:    joined("src_network"),
		Dst:    joined("dest_network"),
		Action: joined("action_type"),
		Page:   max(intParam(q.Get("p"), 1), 1),
		Size:   20,
		Token:  q.Get("t"),
	}
	if _, ok := kindConditions[f.Kind]; !ok {
		f.Kind = ""
	}
	if n := intParam(q.Get("ps"), 0); slices.Contains(sizes, n) {
		f.Size = n
	}
	return f
}

const maxFilterValues = 5

func (w *Web) filtersFrom(q url.Values, sizes []int) (FilterState, error) {
	f := parseFilters(q, sizes)
	network := func(v string) (string, bool) { return v, w.view.nets.KeyOf(v) != "" }
	action := func(v string) (string, bool) {
		i := slices.IndexFunc(msgActionTypes, func(a string) bool { return strings.EqualFold(a, v) })
		if i < 0 {
			return "", false
		}
		return msgActionTypes[i], true
	}
	var ok [3]bool
	f.Src, ok[0] = allowedList(f.Src, network)
	f.Dst, ok[1] = allowedList(f.Dst, network)
	f.Action, ok[2] = allowedList(f.Action, action)
	if !ok[0] || !ok[1] || !ok[2] || (f.Status != "" && !slices.Contains(statusFilters, f.Status)) {
		return f, errNotFound
	}
	return f, nil
}

func allowedList(csv string, allow func(string) (string, bool)) (string, bool) {
	var out []string
	for _, v := range strings.Split(csv, ",") {
		if v = strings.TrimSpace(v); v == "" {
			continue
		}
		c, ok := allow(v)
		if !ok {
			return "", false
		}
		if !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return strings.Join(out, ","), len(out) <= maxFilterValues
}

func (f FilterState) query(withPage bool) url.Values {
	q := url.Values{}
	set := func(k, v string) {
		if v != "" {
			q.Set(k, v)
		}
	}
	set("kind", f.Kind)
	set("status", f.Status)
	set("src_network", f.Src)
	set("dest_network", f.Dst)
	set("action_type", f.Action)
	if f.Size != 20 {
		q.Set("ps", strconv.Itoa(f.Size))
	}
	if withPage && f.Page > 1 {
		q.Set("p", strconv.Itoa(f.Page))
	}
	if f.Token != "" && f.activeCount() > 0 {
		q.Set("t", f.Token)
	}
	return q
}

func hrefWith(base string, q url.Values) string {
	if len(q) == 0 {
		return base
	}
	return base + "?" + q.Encode()
}

func (f FilterState) store() Filter {
	return Filter{Status: f.Status, SrcNetwork: f.Src, DestNetwork: f.Dst, ActionType: f.Action, Kind: f.Kind}
}

func (f FilterState) activeCount() int {
	n := 0
	for _, v := range []string{f.Kind, f.Status, f.Src, f.Dst, f.Action} {
		if v != "" {
			n++
		}
	}
	return n
}

func csvHas(csv, id string) bool {
	for _, v := range strings.Split(csv, ",") {
		if strings.TrimSpace(v) == id {
			return true
		}
	}
	return false
}

type FilterItem struct {
	Label   string
	Value   string
	Checked bool
	Icon    string
	Pill    *Pill
	Search  string
}

type FilterMenu struct {
	Label      string
	Param      string
	Active     bool
	Multi      bool
	Count      int
	Searchable bool
	Wide       bool
	Hidden     []KV
	Items      []FilterItem
}

func (w *Web) filterMenus(f FilterState) []FilterMenu {
	menu := func(label, param, current string, multi bool) FilterMenu {
		m := FilterMenu{Label: label, Param: param, Active: current != "", Multi: multi}
		if multi && current != "" {
			m.Count = len(strings.Split(current, ","))
		}
		q := f.query(false)
		q.Del(param)
		if f.Token != "" {
			q.Set("t", f.Token)
		}
		for _, k := range slices.Sorted(maps.Keys(q)) {
			m.Hidden = append(m.Hidden, KV{k, q.Get(k)})
		}
		return m
	}

	route := menu("Route", "kind", f.Kind, false)
	route.Items = append(route.Items, FilterItem{Label: "All Routes", Checked: f.Kind == ""})
	for _, k := range messageKinds {
		route.Items = append(route.Items, FilterItem{Label: k.Label, Value: k.Value, Checked: f.Kind == k.Value})
	}

	status := menu("Status", "status", f.Status, false)
	status.Items = append(status.Items, FilterItem{Label: "All Status", Checked: f.Status == ""})
	for _, s := range statusFilters {
		p := statusPill(s)
		status.Items = append(status.Items, FilterItem{Label: p.Label, Value: s, Pill: &p, Checked: f.Status == s})
	}

	network := func(label, param, csv string) FilterMenu {
		m := menu(label, param, csv, true)
		m.Searchable, m.Wide = true, true
		for _, nw := range w.view.nets.List() {
			m.Items = append(m.Items, FilterItem{
				Label:   nw.Name,
				Value:   nw.Nid,
				Icon:    nw.Logo,
				Search:  strings.ToLower(nw.Key + " " + nw.Name),
				Checked: csvHas(csv, nw.Nid),
			})
		}
		return m
	}

	action := menu("Action", "action_type", f.Action, true)
	action.Wide = true
	for _, a := range msgActionTypes {
		action.Items = append(action.Items, FilterItem{Label: a, Value: a, Checked: csvHas(f.Action, a)})
	}
	return []FilterMenu{route, status, network("Source", "src_network", f.Src), network("Destination", "dest_network", f.Dst), action}
}

type Pager struct {
	Page, Total, Size       int
	Sizes                   []int
	First, Prev, Next, Last string
	AtStart, AtEnd          bool
	Action                  string
	Hidden                  []KV
}

type KV struct{ Key, Value string }

func newPager(base string, f FilterState, totalPages int, sizes []int) Pager {
	total := max(totalPages, 1)
	page := min(max(f.Page, 1), total)
	at := func(p int) string {
		next := f
		next.Page = p
		return hrefWith(base, next.query(true))
	}
	p := Pager{Page: page, Total: total, Size: f.Size, Sizes: sizes, AtStart: page <= 1, AtEnd: page >= total, Action: base,
		First: at(1), Prev: at(page - 1), Next: at(page + 1), Last: at(total)}
	q := f.query(false)
	q.Del("ps")
	for _, k := range []string{"kind", "status", "src_network", "dest_network", "action_type", "t"} {
		if v := q.Get(k); v != "" {
			p.Hidden = append(p.Hidden, KV{k, v})
		}
	}
	return p
}

type ListData struct {
	Confirm       []KV
	Items         []ListItem
	FiltersActive bool
	ResetHref     string
	Pager         *Pager
	Error         bool
}

type IndexData struct {
	Filters     FilterState
	Menus       []FilterMenu
	ActiveCount int
	Total       string
	List        ListData
	LiveURL     string
}

func (w *Web) loadList(ctx context.Context, f FilterState, sizes []int, base string) (ListData, error) {
	lastPage := maxListRows / f.Size
	f.Page = min(f.Page, lastPage)
	page, err := w.store.Messages(ctx, (f.Page-1)*f.Size, f.Size, f.store())
	if err != nil {
		return ListData{}, err
	}
	pager := newPager(base, f, min(page.Pagination.Total, lastPage), sizes)
	return ListData{
		Items:         w.view.listItems(page.Rows),
		FiltersActive: f.activeCount() > 0,
		ResetHref:     "/",
		Pager:         &pager,
	}, nil
}

func (w *Web) totalText(ctx context.Context) string {
	if w.store == nil {
		return ""
	}
	data, err := w.store.TotalMessages(ctx, Filter{})
	if err != nil {
		log.Printf("total messages: %v", err)
		return ""
	}
	n, _ := data["total"].(int64)
	return formatThousands(n)
}

func formatThousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func (w *Web) index(rw http.ResponseWriter, r *http.Request) error {
	f, err := w.filtersFrom(r.URL.Query(), indexSizes)
	if err != nil {
		return err
	}
	confirmed := f.activeCount() == 0 || w.tokens.valid(f.Token)
	f.Token = w.tokens.issue()
	if !confirmed {
		q := f.query(false)
		var hidden []KV
		for _, k := range slices.Sorted(maps.Keys(q)) {
			hidden = append(hidden, KV{k, q.Get(k)})
		}
		return w.render(rw, http.StatusOK, "index", w.page(r, defaultTitle, IndexData{
			Filters:     f,
			Menus:       w.filterMenus(f),
			ActiveCount: f.activeCount(),
			Total:       w.totalText(r.Context()),
			List:        ListData{Confirm: hidden},
		}))
	}
	list, err := w.loadList(r.Context(), f, indexSizes, "/")
	if errors.Is(err, errBusy) {
		return err
	}
	if err != nil {
		log.Printf("index list: %v", err)
		list = ListData{Error: true}
	}
	data := IndexData{
		Filters:     f,
		Menus:       w.filterMenus(f),
		ActiveCount: f.activeCount(),
		Total:       w.totalText(r.Context()),
		List:        list,
		LiveURL:     hrefWith("/fragments/messages", f.query(true)),
	}
	return w.render(rw, http.StatusOK, "index", w.page(r, defaultTitle, data))
}

func (w *Web) liveFragment(rw http.ResponseWriter, r *http.Request) error {
	f, err := w.filtersFrom(r.URL.Query(), indexSizes)
	if err != nil {
		return err
	}
	if f.activeCount() > 0 && !w.tokens.valid(f.Token) {
		return errNotFound
	}
	list, err := w.loadList(r.Context(), f, indexSizes, "/")
	if err != nil {
		return err
	}
	if total := w.totalText(r.Context()); total != "" {
		rw.Header().Set("X-Total-Messages", total)
	}
	rw.Header().Set("Cache-Control", "no-store")
	return w.execute(rw, http.StatusOK, w.pages["index"], "live", list)
}

func (w *Web) feed(rw http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	f := FilterState{Page: max(intParam(q.Get("p"), 1), 1), Size: 20}
	if n := intParam(q.Get("ps"), 0); slices.Contains(feedSizes, n) {
		f.Size = n
	}
	list, err := w.loadList(r.Context(), f, feedSizes, "/messages")
	if err != nil {
		return err
	}
	return w.render(rw, http.StatusOK, "messages", w.page(r, "Message feed · SODAX Scan", list))
}

type Siblings struct {
	Items      []ListItem
	URL        string
	YoungUntil int64
}

type DetailData struct {
	Detail       Detail
	Siblings     *Siblings
	BackLink     bool
	TycoonReplay string
}

func (w *Web) siblings(ctx context.Context, intentHash, currentID string, createdSec int64, initial []Row) *Siblings {
	if intentHash == "" {
		return nil
	}
	rows := initial
	if rows == nil {
		var err error
		if rows, err = w.store.Search(ctx, intentHash); err != nil {
			log.Printf("siblings %s: %v", intentHash, err)
			rows = nil
		}
	}
	rows = slices.DeleteFunc(slices.Clone(rows), func(r Row) bool { return field(r, "id") == currentID })
	s := &Siblings{
		Items: w.view.listItems(rows),
		URL:   hrefWith("/fragments/siblings", url.Values{"intent": {intentHash}, "exclude": {currentID}}),
	}
	if createdSec > 0 {
		until := time.Unix(createdSec, 0).Add(siblingPollWindow)
		if until.After(w.view.now()) {
			s.YoungUntil = until.UnixMilli()
		}
	}
	return s
}

func (w *Web) resolveIntentTxHash(ctx context.Context, r Row) string {
	if h := field(r, "intent_tx_hash"); h != "" {
		return h
	}
	mint := field(r, "mint_tx_hash")
	if field(r, "action_type") != "CreateIntent" || mint == "" {
		return ""
	}
	rows, err := w.store.Search(ctx, mint)
	if err != nil {
		log.Printf("intent hash lookup for mint %s: %v", mint, err)
		return ""
	}
	for _, m := range rows {
		if field(m, "action_type") == "CreateIntent" && field(m, "intent_tx_hash") != "" {
			return field(m, "intent_tx_hash")
		}
	}
	return ""
}

func (w *Web) message(rw http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if _, err := strconv.ParseInt(id, 10, 64); err != nil {
		return errNotFound
	}
	rows, err := w.store.MessageByID(r.Context(), id)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return errNotFound
	}
	row := rows[0]
	intent := w.resolveIntentTxHash(r.Context(), row)
	d := w.view.detail(row, intent)
	d.Resubmit = w.resubmitFor(r, row, r.URL.RequestURI())
	data := DetailData{Detail: d, Siblings: w.siblings(r.Context(), intent, d.ID, d.CreatedSec, nil), BackLink: true, TycoonReplay: tycoonReplay(w.tycoon, d.ID)}
	settled := data.Siblings == nil || (data.Siblings.YoungUntil == 0 && len(data.Siblings.Items) > 0)
	if rw.Header().Get(pageCacheHeader) != "" && settled && !strings.EqualFold(field(row, "status"), "pending") {
		rw.Header().Set(pageCacheHeader, strconv.Itoa(finishedCacheSeconds))
	}
	return w.render(rw, http.StatusOK, "detail", w.page(r, "Message info · SODAX Scan", data))
}

type SearchData struct {
	Value  string
	List   *ListData
	Detail *DetailData
}

func (w *Web) search(rw http.ResponseWriter, r *http.Request) error {
	value := strings.TrimSpace(r.URL.Query().Get("value"))
	if value == "" || len(value) > 256 {
		return errNotFound
	}
	rows, err := w.store.Search(r.Context(), value)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return errNotFound
	}
	data := SearchData{Value: value}
	if len(rows) > 1 {
		data.List = &ListData{Items: w.view.listItems(rows)}
		return w.render(rw, http.StatusOK, "search", w.page(r, "Search hits · SODAX Scan", data))
	}
	row := rows[0]
	if full, err := w.store.MessageByID(r.Context(), field(row, "id")); err == nil && len(full) == 1 {
		row = full[0]
	}
	intent := w.resolveIntentTxHash(r.Context(), row)
	d := w.view.detail(row, intent)
	d.Resubmit = w.resubmitFor(r, row, r.URL.RequestURI())
	var initial []Row
	if intent != "" && value == intent {
		initial = rows
	}
	data.Detail = &DetailData{Detail: d, Siblings: w.siblings(r.Context(), intent, d.ID, d.CreatedSec, initial)}
	return w.render(rw, http.StatusOK, "search", w.page(r, "Search hits · SODAX Scan", data))
}

func (w *Web) siblingsFragment(rw http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	intent := q.Get("intent")
	if intent == "" || len(intent) > 256 {
		return errNotFound
	}
	rows, err := w.store.Search(r.Context(), intent)
	if err != nil {
		return err
	}
	rows = slices.DeleteFunc(rows, func(m Row) bool { return field(m, "id") == q.Get("exclude") })
	rw.Header().Set("Cache-Control", "no-store")
	return w.execute(rw, http.StatusOK, w.pages["detail"], "siblingsBody", &Siblings{Items: w.view.listItems(rows)})
}
