package ownership

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"os"
	"testing"
	"time"
)

func TestTransfer(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	open := func(name string) *pgx.Conn {
		c, err := pgx.Connect(ctx, os.Getenv(name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close(context.Background()) })
		_, err = c.Exec(ctx, "CREATE TEMP TABLE results (audit_id text primary key,result_id text unique,findings jsonb)")
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	source, target := open("TEST_REQUESTS_DATABASE_URL"), open("TEST_CHECKS_DATABASE_URL")
	if _, err := source.Exec(ctx, `INSERT INTO results VALUES ('a1','r1','["missing-header"]'),('a2','r2','[]')`); err != nil {
		t.Fatal(err)
	}
	n, err := Transfer(ctx, source, target)
	if err != nil || n != 2 {
		t.Fatal(n, err)
	}
	var ok bool
	err = target.QueryRow(ctx, `SELECT count(*)=2 FROM results WHERE (audit_id='a1' AND result_id='r1' AND findings='["missing-header"]') OR (audit_id='a2' AND result_id='r2' AND findings='[]')`).Scan(&ok)
	if err != nil || !ok {
		t.Fatal("data mismatch", err)
	}
	cfg := source.Config()
	cfg.Database = target.Config().Database
	other, err := pgx.ConnectConfig(ctx, cfg)
	if err == nil {
		other.Close(ctx)
		t.Fatal("requests can read checks database")
	}
	var dbErr *pgconn.PgError
	if !errors.As(err, &dbErr) || dbErr.Code != "42501" {
		t.Fatal(err)
	}
}
