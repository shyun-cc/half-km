package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	"github.com/gogf/gf/v2/os/glog"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shyun-cc/half-km/migrations"
)

func migrate(ctx context.Context, name string) error {
	script, err := migrations.Read(name)
	if err != nil {
		return errors.New("expected a filename from the shipped migrations")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required for migration")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return errors.New("could not configure PostgreSQL")
	}
	defer db.Close()

	glog.Info(ctx, "applying schema migration", "migration", name)
	// The shipped files contain their own BEGIN and COMMIT statements.
	if _, err := db.ExecContext(ctx, string(script)); err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) {
			return fmt.Errorf("schema migration failed (SQLSTATE %s)", pg.Code)
		}
		return fmt.Errorf("schema migration failed (%T)", err)
	}
	glog.Info(ctx, "schema migration applied", "migration", name)
	return nil
}
