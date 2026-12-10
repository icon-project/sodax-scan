package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Row = map[string]any

type Store struct {
	pool   *pgxpool.Pool
	counts *countCache
	gate   *dbGate
}

const (
	dbMaxConns      = 4
	dbQueryExecMode = pgx.QueryExecModeExec
)

const (
	dbStatementTimeout = "5s"
	dbGateWait         = 500 * time.Millisecond
	dbHeavySlots       = 1
	lightMaxSkip       = 200
)

func dbPoolConfig() (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig("")
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.DefaultQueryExecMode = dbQueryExecMode
	cfg.MaxConns = dbMaxConns
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = dbStatementTimeout
	return cfg, nil
}

func newStore(ctx context.Context) (*Store, error) {
	cfg, err := dbPoolConfig()
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	gate := newDBGate(dbMaxConns, dbHeavySlots, dbGateWait)
	go gate.reportShed(ctx, time.Minute)
	return &Store{pool: pool, counts: newCountCache(10*time.Second, 500), gate: gate}, nil
}

type Filter struct {
	Status        string
	SrcNetwork    string
	DestNetwork   string
	SrcAddress    string
	DestAddress   string
	FromTimestamp string
	ToTimestamp   string
	ActionType    string
	IntentTxHash  string
	Kind          string
}

var kindConditions = map[string]string{
	"relay":  `(COALESCE(mpc_id, '') = '' AND action_type IS DISTINCT FROM 'SolverMarketPlaceFill' AND sn IS NOT NULL)`,
	"mpc":    `COALESCE(mpc_id, '') <> ''`,
	"hub":    `(COALESCE(mpc_id, '') = '' AND action_type IS DISTINCT FROM 'SolverMarketPlaceFill' AND sn IS NULL)`,
	"solver": `(COALESCE(mpc_id, '') = '' AND action_type = 'SolverMarketPlaceFill')`,
}

var kindOrder = []string{"relay", "mpc", "hub", "solver"}

func (f Filter) where() ([]string, []any, error) {
	var conds []string
	var vals []any
	add := func(tmpl string, v any) {
		vals = append(vals, v)
		conds = append(conds, strings.ReplaceAll(tmpl, "$N", "$"+strconv.Itoa(len(vals))))
	}
	if f.Status != "" {
		add(`LOWER(status) = LOWER($N)`, f.Status)
	}
	if f.SrcNetwork != "" {
		add(`src_network = any(string_to_array($N,','))`, f.SrcNetwork)
	}
	if f.DestNetwork != "" {
		add(`dest_network = any(string_to_array($N,','))`, f.DestNetwork)
	}
	if f.SrcAddress != "" {
		add(`LOWER(src_app) = LOWER($N)`, f.SrcAddress)
	}
	if f.DestAddress != "" {
		add(`LOWER(dest_app) = LOWER($N)`, f.DestAddress)
	}
	if f.FromTimestamp != "" {
		add(`created_at >= $N`, f.FromTimestamp)
	}
	if f.ToTimestamp != "" {
		add(`(created_at <= $N OR dest_block_timestamp <= $N OR response_block_timestamp <= $N OR rollback_block_timestamp <= $N)`, f.ToTimestamp)
	}
	if f.ActionType != "" {
		add(`action_type = any(string_to_array($N,','))`, f.ActionType)
	}
	if f.IntentTxHash != "" {
		add(`intent_tx_hash = $N`, f.IntentTxHash)
	}
	if f.Kind != "" {
		cond, ok := kindConditions[f.Kind]
		if !ok {
			return nil, nil, fmt.Errorf("Unknown kind %q. Use one of: %s", f.Kind, strings.Join(kindOrder, ", "))
		}
		conds = append(conds, cond)
	}
	return conds, vals, nil
}

const listFields = ` id, sn, status, src_network, src_block_number, src_block_timestamp, src_tx_hash, src_app as src_address, src_error,
	dest_network, dest_block_number, dest_block_timestamp, dest_tx_hash, dest_app as dest_address, dest_error,
	response_block_number, response_block_timestamp, response_tx_hash, response_error,
	rollback_block_number, rollback_block_timestamp, rollback_tx_hash, rollback_error,
	action_type, created_at, updated_at, intent_tx_hash, slippage,
	mint_tx_hash, mint_network, mpc_id `

const detailFields = ` id, sn, status, src_network, src_block_number, src_block_timestamp, src_tx_hash, src_app as src_address, src_error,
	dest_network, dest_block_number, dest_block_timestamp, dest_tx_hash, dest_app as dest_address, dest_error,
	response_block_number, response_block_timestamp, response_tx_hash, response_error,
	rollback_block_number, rollback_block_timestamp, rollback_tx_hash, rollback_error,
	value, fee, action_type, action_detail, action_amount_usd, created_at, updated_at, slippage, intent_tx_hash,
	attested_tx_hash, attested_network, hub_burn_tx_hash, hub_burn_network,
	mint_tx_hash, mint_network, sweep_tx_hash, sweep_network,
	release_tx_hash, release_network, mpc_id `

const searchFields = ` id, sn, status, src_network, src_block_number, src_block_timestamp, src_tx_hash, src_app as src_address, src_error,
	dest_network, dest_block_number, dest_block_timestamp, dest_tx_hash, dest_app as dest_address, dest_error,
	response_block_number, response_block_timestamp, response_tx_hash, response_error,
	rollback_block_number, rollback_block_timestamp, rollback_tx_hash, rollback_error,
	value, fee, created_at, updated_at, action_type, action_detail, intent_tx_hash, slippage `

type Pagination struct {
	Total  int `json:"total"`
	Size   int `json:"size"`
	Number int `json:"number"`
}

type MessagePage struct {
	Rows       []Row
	Pagination Pagination
}

func (s *Store) Messages(ctx context.Context, skip, limit int, f Filter) (MessagePage, error) {
	conds, vals, err := f.where()
	if err != nil {
		return MessagePage{}, err
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	filtered := len(conds) > 0
	countRows, err := s.cachedQuery(ctx, filtered, `SELECT count(*) AS count FROM messages`+where, vals)
	if err != nil {
		return MessagePage{}, err
	}
	n := len(vals)
	sql := `SELECT ` + listFields + ` FROM messages` + where +
		` ORDER BY created_at DESC, sn DESC NULLS LAST OFFSET $` + strconv.Itoa(n+1) + ` LIMIT $` + strconv.Itoa(n+2)
	rows, err := s.query(ctx, filtered || skip > lightMaxSkip, sql, append(vals, skip, limit)...)
	if err != nil {
		return MessagePage{}, err
	}
	total := countOf(countRows, "count")
	page := Pagination{Size: limit}
	if limit > 0 {
		page.Total = int(math.Ceil(float64(total) / float64(limit)))
		page.Number = skip/limit + 1
	}
	return MessagePage{Rows: rows, Pagination: page}, nil
}

func (s *Store) MessageByID(ctx context.Context, id string) ([]Row, error) {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid message id %q", id)
	}
	return s.query(ctx, false, `SELECT `+detailFields+` FROM messages WHERE id = $1`, n)
}

func (s *Store) Search(ctx context.Context, value string) ([]Row, error) {
	sn, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		sn = 0
	}
	return s.query(ctx, true, `SELECT `+searchFields+` FROM messages
		WHERE src_tx_hash = $1 OR dest_tx_hash = $1 OR response_tx_hash = $1 OR rollback_tx_hash = $1 OR sn = $2 OR intent_tx_hash = $1
		ORDER BY src_block_timestamp DESC NULLS LAST`, value, sn)
}

func (s *Store) TotalMessages(ctx context.Context, f Filter) (map[string]any, error) {
	data := map[string]any{}
	conds, vals, err := f.where()
	if err != nil {
		return nil, err
	}
	if len(conds) == 0 || (f.SrcNetwork == "" && f.DestNetwork == "") {
		sql := `SELECT count(*) AS total FROM messages`
		if len(conds) > 0 {
			sql += ` WHERE ` + strings.Join(conds, " AND ")
		}
		rows, err := s.cachedQuery(ctx, len(conds) > 0, sql, vals)
		if err != nil {
			return nil, err
		}
		data["total"] = countOf(rows, "total")
		return data, nil
	}
	grouped := func(column string, sub Filter) (map[string]any, error) {
		conds, vals, err := sub.where()
		if err != nil {
			return nil, err
		}
		rows, err := s.cachedQuery(ctx, true, `SELECT `+column+`, count(*) AS total FROM messages WHERE `+strings.Join(conds, " AND ")+
			` GROUP BY `+column+` ORDER BY `+column, vals)
		if err != nil {
			return nil, err
		}
		out := map[string]any{}
		for _, r := range rows {
			out[fmt.Sprint(r[column])] = map[string]int64{"total": countOf([]Row{r}, "total")}
		}
		return out, nil
	}
	if f.SrcNetwork != "" {
		sub := f
		sub.DestNetwork = ""
		if data["src_networks"], err = grouped("src_network", sub); err != nil {
			return nil, err
		}
	}
	if f.DestNetwork != "" {
		sub := f
		sub.SrcNetwork = ""
		if data["dest_networks"], err = grouped("dest_network", sub); err != nil {
			return nil, err
		}
	}
	return data, nil
}

func (s *Store) cachedQuery(ctx context.Context, heavy bool, sql string, vals []any) ([]Row, error) {
	key, _ := json.Marshal([]any{sql, vals})
	return s.counts.get(string(key), func() ([]Row, error) {
		return s.query(context.WithoutCancel(ctx), heavy, sql, vals...)
	})
}

func (s *Store) query(ctx context.Context, heavy bool, sql string, args ...any) ([]Row, error) {
	leave, err := s.gate.enter(ctx, heavy)
	if err != nil {
		return nil, err
	}
	defer leave()
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	fields := rows.FieldDescriptions()
	out := []Row{}
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		r := make(Row, len(fields))
		for i, fd := range fields {
			r[fd.Name] = nodePGValue(fd.DataTypeOID, vals[i])
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func nodePGValue(oid uint32, v any) any {
	if v == nil {
		return nil
	}
	switch oid {
	case pgtype.Int8OID:
		return strconv.FormatInt(v.(int64), 10)
	case pgtype.NumericOID:
		n := v.(pgtype.Numeric)
		b, _ := n.MarshalJSON()
		return strings.Trim(string(b), `"`)
	case pgtype.TimestamptzOID, pgtype.TimestampOID, pgtype.DateOID:
		if t, ok := v.(time.Time); ok {
			return t.UTC().Format("2006-01-02T15:04:05.000Z")
		}
	}
	return v
}

func countOf(rows []Row, col string) int64 {
	if len(rows) == 0 {
		return 0
	}
	n, _ := strconv.ParseInt(fmt.Sprint(rows[0][col]), 10, 64)
	return n
}
