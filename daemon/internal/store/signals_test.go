package store

import (
	"path/filepath"
	"testing"
)

func TestUpdateSignalBoolIsUpdateScansCleanly(t *testing.T) {
	c, err := NewLocal(filepath.Join(t.TempDir(), "test.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatalf("NewLocal failed: %v", err)
	}
	defer c.Close()

	id, err := c.InsertChildSignal(&Signal{
		RawData:  []byte(`{"clusterTitle":"test"}`),
		Tags:     []byte(`[]`),
		Status:   "RESEARCHED",
		Taxonomy: "ALERTE",
		Geo:      "international",
	})
	if err != nil {
		t.Fatalf("InsertChildSignal failed: %v", err)
	}
	sid := ID("1")
	if id != 1 {
		t.Fatalf("expected id=1, got %d", id)
	}

	// bool true must be stored as SQLite integer 1 (never text "true") so scanSignal never fails.
	if err := c.UpdateSignal(sid, map[string]any{"is_update": true}); err != nil {
		t.Fatalf("UpdateSignal(is_update=true) failed: %v", err)
	}
	got, err := c.GetSignalsByStatus("RESEARCHED")
	if err != nil {
		t.Fatalf("GetSignalsByStatus failed after bool update: %v", err)
	}
	if len(got) != 1 || !got[0].IsUpdate {
		t.Fatalf("expected 1 signal with IsUpdate=true, got %+v", got)
	}

	if err := c.UpdateSignal(sid, map[string]any{"is_update": false}); err != nil {
		t.Fatalf("UpdateSignal(is_update=false) failed: %v", err)
	}
	sig, err := c.GetSignal(sid)
	if err != nil {
		t.Fatalf("GetSignal failed after bool false update: %v", err)
	}
	if sig.IsUpdate {
		t.Fatalf("expected IsUpdate=false, got true")
	}
}
