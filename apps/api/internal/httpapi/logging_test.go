package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shyun-cc/half-km/apps/api/internal/runlog"
	"github.com/shyun-cc/shw-gf-lib/middleware"
)

func TestErrorResponseMatchesLogTrace(t *testing.T) {
	runlog.Init(t.Context())
	var output bytes.Buffer
	writer := glog.GetWriter()
	glog.SetWriter(&output)
	t.Cleanup(func() { glog.SetWriter(writer) })

	server := ghttp.GetServer(t.Name())
	server.SetAddr("127.0.0.1:0")
	server.SetDumpRouterMap(false)
	server.Use(middleware.Trace, Recover)
	Bind(server, nil, Auth{})
	server.BindHandler("GET:/database-error", func(r *ghttp.Request) {
		replyError(r, &pgconn.PgError{Code: "08006", Message: "private database detail"})
	})
	server.BindHandler("GET:/panic", func(r *ghttp.Request) {
		panic("private database detail")
	})
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := server.Shutdown(); err != nil {
			t.Error(err)
		}
	})

	const upstreamID = "4bf92f3577b34da6a3ce929d0e0e4736"
	for _, tc := range []struct {
		path   string
		status int
		parent string
	}{
		{"/v1/session", http.StatusUnauthorized, ""},
		{"/database-error", http.StatusInternalServerError, upstreamID},
		{"/panic", http.StatusInternalServerError, ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			output.Reset()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.parent != "" {
				req.Header.Set("traceparent", "00-"+tc.parent+"-00f067aa0ba902b7-01")
			}
			recorder := httptest.NewRecorder()
			server.ServeHTTP(recorder, req)

			var response struct {
				TraceID string `json:"traceId"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil || recorder.Code != tc.status || response.TraceID == "" {
				t.Fatalf("unexpected HTTP response %d: %q (%v)", recorder.Code, recorder.Body.String(), err)
			}
			if tc.parent != "" && response.TraceID != tc.parent {
				t.Fatalf("trace %q did not preserve inbound %q", response.TraceID, tc.parent)
			}
			var log struct {
				ID string `json:"id"`
				CT struct {
					Status int `json:"status"`
				} `json:"ct"`
			}
			if err := json.Unmarshal(output.Bytes(), &log); err != nil || log.ID != response.TraceID || log.CT.Status != tc.status || strings.Count(output.String(), "\n") != 1 {
				t.Fatalf("unexpected log for trace %s: %q (%v)", response.TraceID, output.String(), err)
			}
			if strings.Contains(output.String(), "private database detail") || strings.Contains(recorder.Body.String(), "private database detail") {
				t.Fatal("database detail was exposed")
			}
		})
	}
}
