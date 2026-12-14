package main

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

const dbGuardReason = "these settings protect the shared RDS relayer DB (2026-12-01 CPU incident, see AGENTS.md \"Database load\"); upgrade the DB instance before raising them"

func TestDBPoolKeepsCustomPlans(t *testing.T) {
	cfg, err := dbPoolConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.ConnConfig.DefaultQueryExecMode; got != pgx.QueryExecModeExec {
		t.Fatalf("query exec mode = %v, want QueryExecModeExec: %s", got, dbGuardReason)
	}
}

func TestDBPoolConnectionCap(t *testing.T) {
	cfg, err := dbPoolConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxConns > 4 {
		t.Fatalf("MaxConns = %d, want <= 4: %s", cfg.MaxConns, dbGuardReason)
	}
}
