package runlog

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/gogf/gf/v2/os/glog"
	"github.com/shyun-cc/shw-gf-lib/tracex"
)

func TestJSONLogsAlwaysHaveTraceID(t *testing.T) {
	root := Init(t.Context())
	request := tracex.New(t.Context())
	var output bytes.Buffer
	logger := glog.New()
	logger.SetWriter(&output)
	logger.SetStdoutPrint(false)
	logger.Info(root, "starting service")
	logger.Info(context.Background(), "framework message\nwith a newline")
	logger.Info(Init(request), "request message")

	lines := bufio.NewScanner(&output)
	for _, want := range []string{tracex.FromCtx(root), tracex.FromCtx(root), tracex.FromCtx(request)} {
		var entry struct {
			ID string `json:"id"`
		}
		if !lines.Scan() {
			t.Fatal("missing log line")
		}
		if err := json.Unmarshal(lines.Bytes(), &entry); err != nil || entry.ID == "" || entry.ID != want {
			t.Fatalf("expected trace %q in %q (%v)", want, lines.Text(), err)
		}
	}
	if lines.Scan() || lines.Err() != nil {
		t.Fatal("unexpected output after three JSON lines")
	}
}
