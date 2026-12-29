package nodes

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestReportErrorDedupsRedactsAndExtractsHTTP(t *testing.T) {
	c, err := store.NewLocal(filepath.Join(t.TempDir(), "err.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatalf("NewLocal: %v", err)
	}
	defer c.Close()

	AttachErrorStore(c)
	defer AttachErrorStore(nil)

	ev := ErrorEvent{
		Severity:  "error",
		Component: "rewrite",
		Operation: "call_failed",
		SignalID:  505,
		Model:     "gemini-4-hydrogen",
		KeyIndex:  2,
		Err:       fmt.Errorf("gemini 400: bad key AIzaSyFAKEKEY12345678901234567890"),
		Detail:    map[string]any{"orig_len": 857, "fixed_len": 772},
		NoDiscord: true,
	}
	ReportError(ev)
	ReportError(ev)

	list, err := c.ListDaemonErrors(false, 10)
	if err != nil {
		t.Fatalf("ListDaemonErrors: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 deduplicated error, got %d (%+v)", len(list), list)
	}
	e := list[0]
	if e.Occurrences != 2 {
		t.Fatalf("expected occurrences=2, got %d", e.Occurrences)
	}
	if e.HTTPStatus != 400 {
		t.Fatalf("expected HTTPStatus=400, got %d", e.HTTPStatus)
	}
	if strings.Contains(e.Message, "AIzaSyFAKEKEY") || !strings.Contains(e.Message, "[REDACTED]") {
		t.Fatalf("expected secret redaction, got %q", e.Message)
	}
	if err := c.ResolveDaemonError(e.ID); err != nil {
		t.Fatalf("ResolveDaemonError: %v", err)
	}
	open, _ := c.ListDaemonErrors(false, 10)
	if len(open) != 0 {
		t.Fatalf("expected 0 open errors after resolve, got %d", len(open))
	}
}
