package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

var testNids = map[string]string{
	"near": "15", "sonic": "146", "zcash": "133", "xrp": "66", "monad": "48", "ton": "607",
	"tron": "728126428", "cardano": "1815", "bsc": "56", "avax": "43114",
}

var fixedNow = time.Unix(1786900000, 0)

func testView() *View {
	return &View{nets: newNetworks(testNids), txURLs: map[string]string{"66": "https://xrpscan.com/tx/", "1": "https://solscan.io/tx/{txHash}"}, now: func() time.Time { return fixedNow }}
}

func testWeb(t *testing.T) *Web {
	t.Helper()
	cfg := Config{Networks: testNids, TxURLs: map[string]string{}}
	w, err := newWeb(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.view = testView()
	return w
}

var (
	depositSweepComplete = Row{
		"id": "1", "mpc_id": "133-a1-0", "sn": nil, "status": "executed", "action_type": "deposit", "action_detail": "Deposit",
		"src_network": "133", "src_tx_hash": "ff2865bca206c57c180e401141d67f0d5eff3d190d843b41dbd04de61fbf5445",
		"dest_network": "133", "dest_tx_hash": "ebaf073b4d43a79de77eea0bebf0902e0da012e3e78710781325c258aff9ebca",
		"attested_network": "15", "attested_tx_hash": "GfWe2n7h535KR1v1wKqZHZcEnoKrhxriYqiAtY8PdKjC",
		"mint_network": "146", "mint_tx_hash": "0x14842d3d9dff4630ef8e03aff6c4b3e33235a9c694df32d8a6e1d34b6e4ae975",
		"sweep_network": "133", "sweep_tx_hash": "ebaf073b4d43a79de77eea0bebf0902e0da012e3e78710781325c258aff9ebca",
		"created_at": int32(1786532697), "updated_at": int32(1786533000),
	}
	depositMemoComplete = Row{
		"id": "2", "mpc_id": "66-a2-0", "status": "executed", "action_type": "deposit", "src_network": "66", "dest_network": "66",
		"attested_tx_hash": "5PafFiBnKSukh813Gkgyb4HDLgthmhsJA7KhVDbxfdCL", "mint_network": "146",
		"mint_tx_hash": "0x09eb40d0020d9081a96836d5dbb4acadd81033b146cd95decdcf1bc5171f841e", "created_at": int32(1786600000),
	}
	withdrawalReleased = Row{
		"id": "3", "mpc_id": "133-a3-0", "status": "executed", "action_type": "withdrawal", "src_network": "146", "dest_network": "133",
		"attested_network": "15", "attested_tx_hash": "7TxQNCXtjs2mGRfKovSMKpEF9SdnfZhWu2qyDTGTzQ1J",
		"hub_burn_network": "146", "hub_burn_tx_hash": "0x1f8c", "release_network": "133", "release_tx_hash": "6be3bdd4",
		"created_at": int32(1786700000),
	}
	legacyNonMpc = Row{
		"id": "9", "sn": "42", "status": "executed", "action_type": "transfer", "action_detail": "Transfer",
		"src_network": "4", "src_tx_hash": "0xsrc_legacy", "dest_network": "6", "dest_tx_hash": "0xdest_legacy",
		"created_at": int32(1786840000), "updated_at": int32(1786840100),
	}
	solverFill = Row{
		"id": "10", "sn": nil, "status": "executed", "action_type": "SolverMarketPlaceFill",
		"action_detail": "SolverMarketPlaceFill 398.67386 TRX(tron) -> 133.761844 USDT(tron)",
		"src_network":   "728126428", "src_tx_hash": nil, "dest_network": "728126428", "dest_tx_hash": nil,
		"intent_tx_hash": "IntentHashAAAA1111", "created_at": int32(1791099565),
	}
)

func with(r Row, kv ...any) Row {
	out := Row{}
	for k, v := range r {
		out[k] = v
	}
	for i := 0; i+1 < len(kv); i += 2 {
		out[kv[i].(string)] = kv[i+1]
	}
	return out
}

func stepKeys(s MpcSteps) string {
	var keys []string
	for _, st := range s.Steps {
		keys = append(keys, st.Key)
	}
	return strings.Join(keys, ",")
}

func TestDeriveMpcSteps(t *testing.T) {
	n := newNetworks(testNids)
	cases := []struct {
		name, keys, terminal string
		row                  Row
	}{
		{"deposit sweep chain", "attested,minted,swept", "swept", depositSweepComplete},
		{"deposit memo chain", "attested,minted", "minted", depositMemoComplete},
		{"withdrawal", "attested,released", "released", withdrawalReleased},
		{"unknown kind with hub burn", "attested,released", "released", Row{"hub_burn_tx_hash": "0xb", "dest_network": "133"}},
		{"unknown deposit chain without sweep", "attested,minted", "minted", Row{"action_type": "deposit", "dest_network": "999999", "mint_tx_hash": "0xm"}},
		{"unknown deposit chain with sweep", "attested,minted,swept", "swept", Row{"action_type": "deposit", "dest_network": "999999", "mint_tx_hash": "0xm", "sweep_tx_hash": "0xs"}},
		{"executed without attestation", "released", "released", Row{"action_type": "IntentFilled", "status": "executed", "dest_network": "728126428", "release_tx_hash": "0xr", "release_network": "728126428-0"}},
	}
	for _, c := range cases {
		got := n.deriveMpcSteps(c.row)
		if stepKeys(got) != c.keys || got.TerminalKey != c.terminal {
			t.Errorf("%s: steps=%s terminal=%s", c.name, stepKeys(got), got.TerminalKey)
		}
	}
	for _, s := range n.deriveMpcSteps(depositSweepComplete).Steps {
		if !s.Reached {
			t.Errorf("step %s not reached", s.Key)
		}
	}
	spoofed := with(withdrawalReleased, "attested_network", "999999")
	if s := n.deriveMpcSteps(spoofed).Steps[0]; s.Network != "15" {
		t.Errorf("attested network = %s, want NEAR", s.Network)
	}
	rel := n.deriveMpcSteps(Row{"action_type": "transfer", "release_tx_hash": "0xr", "release_network": "66-0"})
	if rel.Steps[1].Network != "66" {
		t.Errorf("release network = %s", rel.Steps[1].Network)
	}
	pending := n.deriveMpcSteps(Row{"action_type": "Withdraw", "status": "pending", "dest_network": "66", "release_tx_hash": "0xr"})
	if pending.Steps[0].Key != "attested" || pending.Steps[0].Reached {
		t.Errorf("attested should stay pending: %+v", pending.Steps)
	}
}

func TestStatusPill(t *testing.T) {
	for _, s := range statusFilters {
		if statusPill(s).Pill == statusPillFallback.Pill {
			t.Errorf("%s uses fallback pill", s)
		}
	}
	if p := statusPill("ATTESTED"); p.Label != "Attested" || p.Pill != statusPills["attested"].Pill {
		t.Errorf("attested pill = %+v", p)
	}
	for _, s := range []string{"routed", "minted", "swept"} {
		if statusPill(s).Pill != statusPillFallback.Pill {
			t.Errorf("%s should fall back", s)
		}
	}
	if p := statusPill(""); p.Label != "Unknown" {
		t.Errorf("empty status label = %q", p.Label)
	}
}

func TestSerialNo(t *testing.T) {
	cases := map[string]Serial{
		"mpc":    serialNo(depositSweepComplete),
		"fill":   serialNo(solverFill),
		"legacy": serialNo(legacyNonMpc),
		"hub":    serialNo(with(legacyNonMpc, "sn", nil)),
	}
	want := map[string]Serial{"mpc": {Badge: "MPC"}, "fill": {Badge: "Marketplace"}, "legacy": {Number: "42"}, "hub": {Badge: "hub-only"}}
	for k, got := range cases {
		if got != want[k] {
			t.Errorf("%s: %+v", k, got)
		}
	}
	if isMpcTransaction(Row{"mpc_id": ""}) || isMpcTransaction(nil) {
		t.Error("empty mpc_id must not be MPC")
	}
}

func TestActionLabel(t *testing.T) {
	cases := map[string]string{
		"SolverMarketPlaceFill": "Solver fill", "SendMsg": "Send message", "Deposit": "Deposit", "withdrawal": "Withdrawal",
		"SomeNewActionType": "Some new action type", "bridge_out": "Bridge out", "ABCThing": "ABC thing",
		"NFTMint": "NFT mint", "MintNFT": "Mint NFT", "SwapUSDCForETH": "Swap USDC for ETH", "BRIDGE_OUT": "Bridge out", "  ": "",
	}
	for in, want := range cases {
		if got := actionLabel(in); got != want {
			t.Errorf("actionLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTimeAgo(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	cases := map[int64]string{60: "1 minute", 3600: "1 hour", 86400: "1 day", 1: "1 second", 300: "5 minutes", 3 * 3600: "3 hours", 2 * 86400: "2 days", 30: "30 seconds"}
	for back, want := range cases {
		if got := timeAgo(now.Unix()-back, now); got != want {
			t.Errorf("%ds back = %q, want %q", back, got, want)
		}
	}
	if timeAgo(0, now) != "" {
		t.Error("zero time must be empty")
	}
}

func TestListItemRouteAttribution(t *testing.T) {
	v := testView()
	hub := with(legacyNonMpc, "sn", nil, "action_type", "CancelIntent", "src_tx_hash", "0xhubsrc", "dest_tx_hash", nil)
	if it := v.listItem(hub); it.Dst.Hash != "" || it.Src.Hash != "0xhubsrc" {
		t.Errorf("hub dest must not carry a hash: %+v", it)
	}
	rb := v.listItem(with(legacyNonMpc, "rollback_tx_hash", "0xrollback", "dest_tx_hash", nil))
	if rb.Rollback == nil || rb.Rollback.Hash != "0xrollback" || rb.Dst.Hash != "" {
		t.Errorf("rollback attribution: %+v", rb)
	}
	xrp := v.listItem(with(legacyNonMpc, "src_network", "66", "src_tx_hash", "0xABCDEF"))
	if xrp.Src.Hash != "ABCDEF" || xrp.Src.Key != "xrp" {
		t.Errorf("bare hash: %+v", xrp.Src)
	}
	fill := v.listItem(solverFill)
	if fill.Src.Hash != "" || fill.Dst.Hash != "" || fill.Src.Name != "TRON" {
		t.Errorf("fill legs: %+v %+v", fill.Src, fill.Dst)
	}
	if it := v.listItem(legacyNonMpc); it.Ago != "17 hours" {
		t.Errorf("ago = %q", it.Ago)
	}
}

func TestHashLink(t *testing.T) {
	v := testView()
	if l := v.hashLink("66", "0xabc"); l.Href != "https://xrpscan.com/tx/abc" || l.Hash != "abc" {
		t.Errorf("xrp link = %+v", l)
	}
	if l := v.hashLink("1", "sig"); l.Href != "https://solscan.io/tx/sig" {
		t.Errorf("solana link = %+v", l)
	}
	if l := v.hashLink("60", "abc"); l.Href != "https://explorer.hiro.so/txid/0xabc?chain=mainnet" {
		t.Errorf("stacks link = %+v", l)
	}
	if l := v.hashLink("15", "od123"); l.Linkable {
		t.Error("od hashes are not linked")
	}
}

func TestFilterForms(t *testing.T) {
	f := parseFilters(url.Values{"src_network": {"146", "15"}, "kind": {"bogus"}, "ps": {"7"}, "p": {"3"}}, indexSizes)
	if f.Kind != "" || f.Size != 20 || f.Page != 3 || f.Src != "146,15" {
		t.Errorf("parse = %+v", f)
	}
	w := testWeb(t)
	menus := w.filterMenus(FilterState{Src: "146", Kind: "relay", Size: 50})
	src := menus[2]
	if !src.Active || !src.Multi || src.Param != "src_network" || src.Count != 1 {
		t.Errorf("source menu = %+v", src)
	}
	if fmt.Sprint(src.Hidden) != "[{kind relay} {ps 50}]" {
		t.Errorf("source hidden = %v", src.Hidden)
	}
	for _, it := range src.Items {
		if it.Value == "146" && !it.Checked || it.Value == "15" && it.Checked {
			t.Errorf("item = %+v", it)
		}
	}
	p := newPager("/", FilterState{Page: 3, Size: 20, Src: "146"}, 5, indexSizes)
	if p.Page != 3 || p.Prev != "/?p=2&src_network=146" || p.Next != "/?p=4&src_network=146" || p.First != "/?src_network=146" {
		t.Errorf("pager = %+v", p)
	}
	if formatThousands(1234567) != "1,234,567" || formatThousands(12) != "12" {
		t.Error("formatThousands")
	}
}

func TestFiltersRejectCrawlerCombos(t *testing.T) {
	w := testWeb(t)
	good, err := w.filtersFrom(url.Values{"src_network": {"146,15,146"}, "action_type": {"deposit"}, "status": {"Executed"}}, indexSizes)
	if err != nil || good.Src != "146,15" || good.Action != "Deposit" || good.Status != "executed" {
		t.Errorf("good = %+v, %v", good, err)
	}
	for name, q := range map[string]url.Values{
		"unknown network": {"dest_network": {"146,1768124270"}},
		"too many":        {"src_network": {"146,15,146,15"}, "dest_network": {"146", "15", "133", "66", "48", "607"}},
		"unknown action":  {"action_type": {"drop table"}},
		"unknown status":  {"status": {"weird"}},
	} {
		if _, err := w.filtersFrom(q, indexSizes); !errors.Is(err, errNotFound) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestTickerSkipsNullPrices(t *testing.T) {
	price, change := 12.345, -1.5
	items := tickerItems([]coingeckoAsset{{Symbol: "a", Price: &price, Change24h: &change}, {Symbol: "b"}, {Symbol: "c", Price: &price}})
	if len(items) != 2 || items[0].Price != "$12.35" || items[0].Up || items[0].Change != "1.50%" || items[1].Change != "0.00%" {
		t.Errorf("items = %+v", items)
	}
}

func renderPage(t *testing.T, w *Web, name string, content any) string {
	t.Helper()
	rec := httptest.NewRecorder()
	page := Page{Title: "t", Year: 2026, Content: content, Assets: []TickerItem{{Symbol: "btc", Image: "https://coin-images.coingecko.com/x.png", Price: "$1.00", Up: true, Change: "1.00%"}}}
	if err := w.render(rec, http.StatusOK, name, page); err != nil {
		t.Fatalf("render %s: %v", name, err)
	}
	return rec.Body.String()
}

func TestRenderPages(t *testing.T) {
	w := testWeb(t)
	v := w.view
	items := v.listItems([]Row{legacyNonMpc, solverFill, depositSweepComplete, with(legacyNonMpc, "id", "11", "rollback_tx_hash", "0xrollback", "dest_tx_hash", nil)})
	f := FilterState{Page: 1, Size: 20, Src: "146"}
	pager := newPager("/", f, 3, indexSizes)
	index := renderPage(t, w, "index", IndexData{Filters: f, Menus: w.filterMenus(f), ActiveCount: 1, Total: "1,234", List: ListData{Items: items, Pager: &pager}, LiveURL: "/fragments/messages?src_network=146"})
	for _, want := range []string{`data-hash="0xsrc_legacy"`, `data-hash="0xdest_legacy"`, "Marketplace", "Filters · 1", "Page 1 of 3", `href="/messages/9"`, "Rolled back on", "1,234"} {
		if !strings.Contains(index, want) {
			t.Errorf("index missing %q", want)
		}
	}
	if !strings.Contains(index, `type="checkbox" name="src_network" value="146" data-label="Sonic" checked`) {
		t.Error("source menu should render a checked Sonic checkbox")
	}
	if regexp.MustCompile(`href="/\?[^"]*(kind|status|src_network|dest_network|action_type)=[^"]*"[^>]*class="menu-item`).MatchString(index) {
		t.Error("filter menus must be forms, not crawlable links")
	}
	if regexp.MustCompile(`style=`).MatchString(index) {
		t.Error("inline style attributes break the CSP")
	}

	empty := renderPage(t, w, "index", IndexData{Menus: w.filterMenus(f), List: ListData{FiltersActive: true, ResetHref: "/"}})
	if !strings.Contains(empty, "No messages match these filters") {
		t.Error("empty filtered state missing")
	}

	sib := &Siblings{Items: v.listItems([]Row{legacyNonMpc}), URL: "/fragments/siblings?intent=x", YoungUntil: 1}
	detail := renderPage(t, w, "detail", DetailData{Detail: v.detail(depositSweepComplete, "0xintent"), Siblings: sib, BackLink: true})
	for _, want := range []string{"MPC ID", "133-a1-0", "Swept (destination)", "Attested", "Related intent messages (1)", "data-siblings-url", "/messages/search?value=0xintent", "Back to Messages"} {
		if !strings.Contains(detail, want) {
			t.Errorf("mpc detail missing %q", want)
		}
	}

	fill := renderPage(t, w, "search", SearchData{Detail: &DetailData{Detail: v.detail(solverFill, "IntentHashAAAA1111"), Siblings: &Siblings{}}})
	for _, want := range []string{"TRON", "Marketplace", "No related intent messages yet."} {
		if !strings.Contains(fill, want) {
			t.Errorf("fill detail missing %q", want)
		}
	}

	hub := renderPage(t, w, "detail", DetailData{Detail: v.detail(with(legacyNonMpc, "sn", nil, "src_network", "146", "src_tx_hash", "0xhub"), "")})
	if strings.Count(hub, `data-hash="0xhub"`) != 2 {
		t.Error("hub-only detail should mirror the source hash as destination")
	}

	list := renderPage(t, w, "search", SearchData{List: &ListData{Items: items}})
	if !strings.Contains(list, "Search") || !strings.Contains(list, "0xsrc_legacy") {
		t.Error("search list render")
	}
	if nf := renderPage(t, w, "notfound", 404); !strings.Contains(nf, "Page not found") {
		t.Error("404 page")
	}
}

func TestRoutesRegisterAndServeStatic(t *testing.T) {
	w := testWeb(t)
	mux := http.NewServeMux()
	(&API{}).routes(mux)
	w.routes(mux)
	for path, want := range map[string]int{"/static/app.css": 200, "/images/network-sonic.png": 200, "/favicon.ico": 200, "/nope": 404, "/messages/abc": 404} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != want {
			t.Errorf("%s = %d, want %d", path, rec.Code, want)
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s missing CSP", path)
		}
	}
}

func TestRobotsTxtBlocksFilterURLs(t *testing.T) {
	w := testWeb(t)
	mux := http.NewServeMux()
	w.routes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/robots.txt", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	for _, want := range []string{"Disallow: /*?", "Disallow: /api/", "Disallow: /fragments/", "User-agent: meta-externalagent"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("robots.txt missing %q", want)
		}
	}
}

func TestFilterTokens(t *testing.T) {
	now := time.Unix(1786900000, 0)
	tok := &filterTokens{key: []byte("k"), now: func() time.Time { return now }}
	issued := tok.issue()
	if !tok.valid(issued) || tok.valid("") || tok.valid("deadbeefdeadbeef") {
		t.Fatal("fresh token checks")
	}
	tok.now = func() time.Time { return now.Add(23 * time.Hour) }
	if !tok.valid(issued) {
		t.Error("token should last 24h")
	}
	tok.now = func() time.Time { return now.Add(25 * time.Hour) }
	if tok.valid(issued) {
		t.Error("token should expire")
	}
}

func TestFilteredPageWithoutTokenSkipsDB(t *testing.T) {
	w := testWeb(t)
	mux := http.NewServeMux()
	w.routes(mux)
	for _, path := range []string{"/?src_network=146", "/?src_network=146&t=bogus"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, "Show results") || !strings.Contains(body, `name="t" value="`+w.tokens.issue()+`"`) {
			t.Errorf("%s: status %d, confirm step missing", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/fragments/messages?src_network=146", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("fragment without token: status %d", rec.Code)
	}
}
