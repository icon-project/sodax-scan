package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func str(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(t), 'f', -1, 32)
	default:
		return fmt.Sprint(t)
	}
}

func field(r Row, key string) string { return str(r[key]) }

func unixSeconds(v any) int64 {
	s := str(v)
	if s == "" {
		return 0
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return int64(f)
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.Unix()
	}
	return 0
}

func isMpcTransaction(r Row) bool { return r != nil && field(r, "mpc_id") != "" }

func isSolverFill(r Row) bool { return r != nil && field(r, "action_type") == "SolverMarketPlaceFill" }

type Pill struct{ Pill, Dot, Label string }

var statusPills = map[string]Pill{
	"executed":   {Pill: "bg-st-executed text-st-executed-fg", Dot: "bg-st-executed-dot"},
	"failed":     {Pill: "bg-st-failed text-st-failed-fg", Dot: "bg-st-failed-dot"},
	"rollbacked": {Pill: "bg-st-rollbacked text-st-rollbacked-fg", Dot: "bg-st-rollbacked-dot"},
	"delivered":  {Pill: "bg-st-delivered text-st-delivered-fg", Dot: "bg-st-delivered-dot"},
	"attested":   {Pill: "bg-st-attested text-st-attested-fg", Dot: "bg-st-attested-dot"},
	"pending":    {Pill: "bg-st-pending text-st-pending-fg !border-st-pending-border", Dot: "bg-transparent border border-fg-subtle"},
}

var statusPillFallback = Pill{Pill: "bg-st-fallback text-st-fallback-fg", Dot: "bg-st-fallback-dot"}

func statusPill(status string) Pill {
	s := strings.ToLower(status)
	p, ok := statusPills[s]
	if !ok {
		p = statusPillFallback
	}
	label := s
	if label == "" {
		label = "unknown"
	}
	p.Label = strings.ToUpper(label[:1]) + label[1:]
	return p
}

type Serial struct{ Badge, Number string }

func serialNo(r Row) Serial {
	switch {
	case isMpcTransaction(r):
		return Serial{Badge: "MPC"}
	case isSolverFill(r):
		return Serial{Badge: "Marketplace"}
	case r["sn"] == nil:
		return Serial{Badge: "hub-only"}
	}
	return Serial{Number: field(r, "sn")}
}

var actionLabels = map[string]string{
	"SendMsg":               "Send message",
	"SolverMarketPlaceFill": "Solver fill",
	"IntentFilled":          "Intent filled",
	"CreateIntent":          "Create intent",
	"CancelIntent":          "Cancel intent",
}

var (
	reSeparators = regexp.MustCompile(`[_-]+`)
	reLowerUpper = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	reAcronym    = regexp.MustCompile(`([A-Z]+)([A-Z][a-z])`)
	reSpaces     = regexp.MustCompile(`\s+`)
	reAllCaps    = regexp.MustCompile(`^[A-Z][A-Z0-9]+$`)
)

func actionLabel(actionType string) string {
	raw := strings.TrimSpace(actionType)
	if raw == "" {
		return ""
	}
	if l, ok := actionLabels[raw]; ok {
		return l
	}
	spaced := reSeparators.ReplaceAllString(raw, " ")
	spaced = reLowerUpper.ReplaceAllString(spaced, "$1 $2")
	spaced = reAcronym.ReplaceAllString(spaced, "$1 $2")
	spaced = strings.TrimSpace(reSpaces.ReplaceAllString(spaced, " "))
	shouting := spaced == strings.ToUpper(spaced)
	words := strings.Split(spaced, " ")
	for i, w := range words {
		if shouting || !reAllCaps.MatchString(w) {
			words[i] = strings.ToLower(w)
		}
	}
	out := strings.Join(words, " ")
	return strings.ToUpper(out[:1]) + out[1:]
}

func timeAgo(unixSec int64, now time.Time) string {
	if unixSec == 0 {
		return ""
	}
	d := now.Sub(time.Unix(unixSec, 0)).Milliseconds()
	abs := math.Abs(float64(d))
	var n float64
	var unit string
	switch {
	case abs >= 86400000:
		n, unit = math.Round(float64(d)/86400000), "day"
	case abs >= 3600000:
		n, unit = math.Round(float64(d)/3600000), "hour"
	case abs >= 60000:
		n, unit = math.Round(float64(d)/60000), "minute"
	case abs >= 1000:
		n, unit = math.Round(float64(d)/1000), "second"
	default:
		n, unit = float64(d), "millisecond"
	}
	if n != 1 && n != -1 {
		unit += "s"
	}
	return strconv.FormatFloat(n, 'f', -1, 64) + " " + unit
}

func utcString(unixSec int64) string {
	return time.Unix(unixSec, 0).UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
}

func truncateHash(h string) string {
	r := []rune(h)
	if len(r) <= 15 {
		return h
	}
	return string(r[:7]) + "…" + string(r[len(r)-7:])
}

func displayHash(network, hash string) string {
	if bareHashNetworks[network] {
		return strings.TrimPrefix(hash, "0x")
	}
	return hash
}

type Leg struct {
	Key     string
	Name    string
	Icon    string
	Network string
	Hash    string
	Short   string
}

func (v *View) leg(network, hash string) Leg {
	l := Leg{Network: network, Key: v.nets.KeyOf(network)}
	if l.Key != "" {
		l.Name = displayName(l.Key)
		l.Icon = "/images/network-" + l.Key + ".png"
	}
	if hash != "" {
		l.Hash = displayHash(network, hash)
		l.Short = truncateHash(l.Hash)
	}
	return l
}

type Rollback struct{ Title, Hash, Short string }

func (v *View) rollbackLine(r Row) *Rollback {
	h := field(r, "rollback_tx_hash")
	if h == "" {
		return nil
	}
	src := field(r, "src_network")
	title := "Rolled back on the source chain"
	if k := v.nets.KeyOf(src); k != "" {
		title = "Rolled back on " + displayName(k)
	}
	shown := displayHash(src, h)
	return &Rollback{Title: title, Hash: shown, Short: truncateHash(shown)}
}

func routeDestHash(r Row) string {
	if isSolverFill(r) {
		return ""
	}
	return field(r, "dest_tx_hash")
}

type ListItem struct {
	ID       string
	Status   Pill
	Serial   Serial
	Fill     bool
	Src      Leg
	Dst      Leg
	Rollback *Rollback
	Action   string
	Ago      string
}

func (v *View) listItem(r Row) ListItem {
	fill := isSolverFill(r)
	srcHash := field(r, "src_tx_hash")
	if fill {
		srcHash = ""
	}
	return ListItem{
		ID:       field(r, "id"),
		Status:   statusPill(field(r, "status")),
		Serial:   serialNo(r),
		Fill:     fill,
		Src:      v.leg(field(r, "src_network"), srcHash),
		Dst:      v.leg(field(r, "dest_network"), routeDestHash(r)),
		Rollback: v.rollbackLine(r),
		Action:   actionLabel(field(r, "action_type")),
		Ago:      timeAgo(unixSeconds(r["created_at"]), v.now()),
	}
}

func (v *View) listItems(rows []Row) []ListItem {
	out := make([]ListItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, v.listItem(r))
	}
	return out
}

type HashLink struct {
	Leg
	Href     string
	Linkable bool
}

func (v *View) hashLink(network, hash string) HashLink {
	if hash == "" {
		return HashLink{}
	}
	scan := strings.TrimRight(v.txURLs[network], "/")
	href := scan + "/" + hash
	switch {
	case network == "1" || network == "10002":
		href = strings.ReplaceAll(scan, "{txHash}", hash)
	case network == "60":
		h := hash
		if !strings.HasPrefix(h, "0x") {
			h = "0x" + h
		}
		href = "https://explorer.hiro.so/txid/" + h + "?chain=mainnet"
	case bareHashNetworks[network]:
		href = scan + "/" + strings.TrimPrefix(hash, "0x")
	}
	l := v.leg(network, hash)
	return HashLink{Leg: l, Href: href, Linkable: !strings.HasPrefix(strings.ToLower(hash), "od")}
}

type TimeCell struct{ Relative, UTC string }

func (v *View) timeCell(val any) TimeCell {
	s := unixSeconds(val)
	if s == 0 {
		return TimeCell{}
	}
	return TimeCell{Relative: timeAgo(s, v.now()) + " ago", UTC: utcString(s)}
}

type Step struct {
	Key      string
	Label    string
	Network  string
	Hash     string
	Reached  bool
	Terminal bool
}

type MpcSteps struct {
	Kind        string
	Mode        string
	Steps       []Step
	TerminalKey string
}

func mpcKindOf(r Row) string {
	t := strings.ToLower(field(r, "action_type"))
	switch t {
	case "deposit", "withdrawal", "transfer":
		return t
	}
	if r["hub_burn_tx_hash"] != nil {
		return "withdrawal"
	}
	if r["release_tx_hash"] != nil {
		return "transfer"
	}
	return "deposit"
}

func (n *Networks) deriveMpcSteps(r Row) MpcSteps {
	kind := mpcKindOf(r)
	attested := Step{Key: "attested", Label: "Attested", Network: n.NidOf("near"), Hash: field(r, "attested_tx_hash")}
	minted := Step{Key: "minted", Label: "Minted", Network: field(r, "mint_network"), Hash: field(r, "mint_tx_hash")}
	swept := Step{Key: "swept", Label: "Swept", Network: field(r, "sweep_network"), Hash: field(r, "sweep_tx_hash")}
	releaseNet, _, _ := strings.Cut(field(r, "release_network"), "-")
	released := Step{Key: "released", Label: "Released", Network: releaseNet, Hash: field(r, "release_tx_hash")}

	var res MpcSteps
	res.Kind = kind
	var raw []Step
	switch kind {
	case "withdrawal", "transfer":
		raw, res.TerminalKey = []Step{attested, released}, "released"
	default:
		res.Mode = n.ChainMode(field(r, "dest_network"))
		switch res.Mode {
		case "memo":
			raw, res.TerminalKey = []Step{attested, minted}, "minted"
		case "sweep":
			raw, res.TerminalKey = []Step{attested, minted, swept}, "swept"
		default:
			if r["sweep_tx_hash"] != nil {
				raw, res.TerminalKey = []Step{attested, minted, swept}, "swept"
			} else {
				raw, res.TerminalKey = []Step{attested, minted}, "minted"
			}
		}
	}
	finished := false
	for i := range raw {
		raw[i].Reached = raw[i].Hash != ""
		raw[i].Terminal = raw[i].Key == res.TerminalKey
		if raw[i].Terminal && raw[i].Reached && field(r, "status") == "executed" {
			finished = true
		}
	}
	for _, s := range raw {
		if finished && !s.Reached && s.Key == "attested" {
			continue
		}
		res.Steps = append(res.Steps, s)
	}
	return res
}

type DetailStep struct {
	Label   string
	Reached bool
	Link    HashLink
}

type Detail struct {
	ID         string
	Status     Pill
	Serial     Serial
	IsMpc      bool
	Fill       bool
	MpcID      string
	IntentHash string
	Src        HashLink
	Dst        HashLink
	SrcChain   Leg
	DstChain   Leg
	Steps      []DetailStep
	Action     string
	Fee        string
	Slippage   string
	Created    TimeCell
	Updated    TimeCell
	CreatedSec int64
}

func (v *View) detail(r Row, intentHash string) Detail {
	d := Detail{
		ID:         field(r, "id"),
		Status:     statusPill(field(r, "status")),
		Serial:     serialNo(r),
		IsMpc:      isMpcTransaction(r),
		Fill:       isSolverFill(r),
		MpcID:      field(r, "mpc_id"),
		IntentHash: intentHash,
		Action:     field(r, "action_detail"),
		Fee:        field(r, "fee"),
		Slippage:   field(r, "slippage"),
		Created:    v.timeCell(r["created_at"]),
		Updated:    v.timeCell(r["updated_at"]),
		CreatedSec: unixSeconds(r["created_at"]),
	}
	src, dst := field(r, "src_network"), field(r, "dest_network")
	d.Src = v.hashLink(src, field(r, "src_tx_hash"))
	switch {
	case d.Fill:
		d.SrcChain, d.DstChain = v.leg(src, ""), v.leg(dst, "")
	case r["sn"] == nil && !d.IsMpc:
		d.Dst = d.Src
	default:
		d.Dst = v.hashLink(dst, field(r, "dest_tx_hash"))
	}
	if d.IsMpc {
		for _, s := range v.nets.deriveMpcSteps(r).Steps {
			label := s.Label
			if s.Key == "released" {
				label = "Destination transaction hash"
			} else if s.Terminal {
				label += " (destination)"
			}
			ds := DetailStep{Label: label, Reached: s.Reached}
			if s.Reached {
				ds.Link = v.hashLink(s.Network, s.Hash)
			}
			d.Steps = append(d.Steps, ds)
		}
	}
	return d
}
