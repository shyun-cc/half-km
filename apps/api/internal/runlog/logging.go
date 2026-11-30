// Package runlog initializes the application's structured runtime logging.
package runlog

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/os/glog"
	"github.com/shyun-cc/shw-gf-lib/logging"
	"github.com/shyun-cc/shw-gf-lib/tracex"
)

var processTraceID = sync.OnceValue(func() string {
	_, id := tracex.Ensure(context.Background())
	logging.Setup()

	// The public formatter omits id when GoFrame logs without a span context.
	formatJSON := glog.GetDefaultHandler()
	glog.SetDefaultHandler(func(ctx context.Context, in *glog.HandlerInput) {
		if in.TraceId == "" {
			in.TraceId = id
		}
		formatJSON(ctx, in)
	})
	return id
})

// Init installs the default formatter and gives the caller a root trace.
func Init(ctx context.Context) context.Context {
	id := processTraceID()
	if tracex.FromCtx(ctx) != "" {
		return ctx
	}
	ctx, _ = tracex.WithTraceID(ctx, id)
	return ctx
}
