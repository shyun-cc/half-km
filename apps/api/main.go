package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/shyun-cc/half-km/apps/api/internal/httpapi"
	"github.com/shyun-cc/half-km/apps/api/internal/runlog"
	"github.com/shyun-cc/half-km/apps/api/internal/workflow"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/shyun-cc/shw-gf-lib/middleware"
	"github.com/shyun-cc/shw-gf-lib/response"
)

func main() {
	ctx := runlog.Init(context.Background())
	if err := run(ctx, os.Args[1:]); err != nil {
		glog.Error(ctx, err.Error())
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	switch {
	case len(args) == 0:
		glog.Info(ctx, "starting Half Kilometer", "command", "serve")
		return serve(ctx)
	case len(args) == 2 && args[0] == "migrate":
		glog.Info(ctx, "starting Half Kilometer", "command", "migrate")
		return migrate(ctx, args[1])
	default:
		return errors.New("usage: half-km [migrate <filename>]")
	}
}

func serve(ctx context.Context) error {
	server := ghttp.GetServer()
	server.SetDumpRouterMap(false)
	server.Use(middleware.Trace, httpapi.Recover)
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server.SetAddr(addr)
	server.BindHandler("GET:/health", func(r *ghttp.Request) {
		response.Success(r, map[string]string{"status": "ok"})
	})

	dsn := os.Getenv("DATABASE_URL")
	if dsn != "" {
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			return errors.New("could not configure PostgreSQL")
		}
		defer db.Close()
		db.SetMaxOpenConns(5)
		db.SetMaxIdleConns(2)
		auth, err := httpapi.LoadAuth(os.Getenv("HALFKM_AUTH_FILE"))
		if err != nil {
			return errors.New("could not load HALFKM_AUTH_FILE")
		}
		httpapi.Bind(server, db, auth)
		glog.Info(ctx, "PostgreSQL connection pool configured")
		workerContext, stopWorker := context.WithCancel(ctx)
		defer stopWorker()
		go workflow.RunWorker(workerContext, db)
		server.BindHandler("GET:/ready", func(r *ghttp.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), time.Second)
			defer cancel()
			var migrated bool
			err := db.QueryRowContext(ctx, "SELECT to_regclass('coupon_uses') IS NOT NULL").Scan(&migrated)
			if err != nil || !migrated {
				httpapi.Fail(r, http.StatusServiceUnavailable, "database or schema unavailable")
				return
			}
			response.Success(r, map[string]string{"status": "ready"})
		})
	}
	if root := os.Getenv("HALFKM_WEB_DIR"); root != "" {
		if err := bindWeb(server, root); err != nil {
			return err
		}
	}
	server.Run()
	return nil
}
