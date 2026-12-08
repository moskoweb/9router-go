package db

import (
	"context"
	"testing"
)

// TestSetConnectionResetWeekday_RoundTrip covers the full round-trip: write
// 0, write 6, clear to nil, and reject an out-of-range value without
// touching the stored column.
func TestSetConnectionResetWeekday_RoundTrip(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	repo := NewRepo(database)

	p1 := 1
	if err := repo.CreateProviderConnectionFull(context.Background(), "conn-rw", "claude", "oauth", "Claude RW", &p1, `{}`); err != nil {
		t.Fatalf("create connection: %v", err)
	}

	tests := []struct {
		name    string
		weekday *int
		wantErr bool
	}{
		{name: "sunday (0)", weekday: intPtr(0)},
		{name: "saturday (6)", weekday: intPtr(6)},
		{name: "clear to nil", weekday: nil},
		{name: "mid-week (3)", weekday: intPtr(3)},
		{name: "negative rejected", weekday: intPtr(-1), wantErr: true},
		{name: "out of range rejected", weekday: intPtr(7), wantErr: true},
	}

	// The last successfully-applied value, so a rejected write's expectation
	// can assert the column was left untouched rather than guessing nil.
	lastGood := (*int)(nil)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.SetConnectionResetWeekday("conn-rw", tt.weekday)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for weekday %v, got nil", derefInt(tt.weekday))
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error for weekday %v: %v", derefInt(tt.weekday), err)
				}
				lastGood = tt.weekday
			}

			conn, getErr := repo.GetProviderConnectionByID("conn-rw")
			if getErr != nil {
				t.Fatalf("get connection: %v", getErr)
			}
			if conn == nil {
				t.Fatal("connection not found")
			}
			if !intPtrEqual(conn.ResetWeekday, lastGood) {
				t.Fatalf("expected stored resetWeekday %v, got %v", derefInt(lastGood), derefInt(conn.ResetWeekday))
			}
		})
	}
}

func intPtr(v int) *int { return &v }

func derefInt(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func intPtrEqual(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
