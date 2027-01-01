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

func TestInsertSignalsPersistTriageFields(t *testing.T) {
	c, err := NewLocal(filepath.Join(t.TempDir(), "test.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatalf("NewLocal failed: %v", err)
	}
	defer c.Close()

	threadID := int64(7)
	parentID := int64(1)
	if err := c.InsertRawSignal(&Signal{
		RawData:      []byte(`{"clusterTitle":"raw"}`),
		Tags:         []byte(`["radar"]`),
		Status:       "RESEARCHED",
		Taxonomy:     "FLASH",
		Geo:          "france",
		IsUpdate:     true,
		ThreadID:     &threadID,
		TriageAction: "DESK_BRAIN",
		TriageScore:  72,
		SourceCount:  3,
	}); err != nil {
		t.Fatalf("InsertRawSignal failed: %v", err)
	}

	childID, err := c.InsertChildSignal(&Signal{
		RawData:        []byte(`{"clusterTitle":"child"}`),
		Tags:           []byte(`["radar","update"]`),
		Status:         "RESEARCHED",
		Taxonomy:       "FLASH",
		Geo:            "france",
		ParentSignalID: &parentID,
		IsUpdate:       true,
		ThreadID:       &threadID,
		TriageAction:   "DESK_BRAIN",
		TriageScore:    72,
		SourceCount:    2,
	})
	if err != nil {
		t.Fatalf("InsertChildSignal failed: %v", err)
	}

	for _, tc := range []struct {
		id     string
		parent bool
		src    int
	}{
		{"1", false, 3},
		{"2", true, 2},
	} {
		if tc.id == "2" && childID != 2 {
			t.Fatalf("expected childID=2, got %d", childID)
		}
		var isUpd, src int
		var tid sqlNullInt64
		var action sqlNullString
		var score float64
		var pid sqlNullInt64
		if err := c.db.QueryRow(
			`SELECT is_update, thread_id, triage_action, triage_score, source_count, parent_signal_id FROM daemon_signals WHERE id = ?`,
			tc.id,
		).Scan(&isUpd, &tid, &action, &score, &src, &pid); err != nil {
			t.Fatalf("query id=%s failed: %v", tc.id, err)
		}
		if isUpd != 1 || !tid.Valid || tid.Int64 != 7 || action.String != "DESK_BRAIN" || score != 72 || src != tc.src {
			t.Fatalf("id=%s unexpected row: isUpd=%d tid=%+v action=%+v score=%.1f src=%d", tc.id, isUpd, tid, action, score, src)
		}
		if tc.parent && (!pid.Valid || pid.Int64 != 1) {
			t.Fatalf("id=%s expected parent_signal_id=1, got %+v", tc.id, pid)
		}
	}
}

type sqlNullInt64 struct {
	Int64 int64
	Valid bool
}

func (n *sqlNullInt64) Scan(src any) error {
	if src == nil {
		n.Int64, n.Valid = 0, false
		return nil
	}
	v, ok := src.(int64)
	if !ok {
		return nil
	}
	n.Int64, n.Valid = v, true
	return nil
}

type sqlNullString struct {
	String string
	Valid  bool
}

func (n *sqlNullString) Scan(src any) error {
	if src == nil {
		n.String, n.Valid = "", false
		return nil
	}
	switch v := src.(type) {
	case string:
		n.String, n.Valid = v, true
	case []byte:
		n.String, n.Valid = string(v), true
	}
	return nil
}
