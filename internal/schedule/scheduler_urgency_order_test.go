package schedule

import (
	"context"
	"testing"
	"time"
)

// TestDueConnectionsByUrgency pins the deterministic ordering decision: when
// more than one connection of the same provider is due in the same tick, the
// one whose declared resetWeekday estimates a reset within 48h is visited
// first. This is a visiting-order guarantee, not a mutual-exclusion one — see
// the doc comment on dueConnectionsByUrgency for why a shared ping budget
// does not fit this scheduler's per-connection design.
func TestDueConnectionsByUrgency(t *testing.T) {
	sched := &Schedule{Enabled: true, Anchor: "09:30", Timezone: "UTC", WindowHours: 5, SlotsPerDay: 3}
	now := time.Date(2026, 3, 4, 9, 31, 0, 0, time.UTC) // Wednesday, inside grace

	soonWeekday := 4 // Thursday: within 48h of this Wednesday morning
	farWeekday := 1  // Monday: more than 48h out

	cfg := Config{
		Schedules: map[string]*Schedule{
			"conn-far":    sched,
			"conn-soon":   sched,
			"conn-no-est": sched,
		},
		ResetWeekdays: map[string]*int{
			"conn-far":  &farWeekday,
			"conn-soon": &soonWeekday,
			// conn-no-est has no entry: unknown urgency, sorts after both.
		},
	}

	order := dueConnectionsByUrgency(cfg, now)
	if len(order) != 3 {
		t.Fatalf("expected 3 connections, got %v", order)
	}
	if order[0] != "conn-soon" {
		t.Fatalf("expected conn-soon (reset within 48h) first, got order %v", order)
	}
	// conn-far and conn-no-est are both outside the urgency window, so their
	// relative order falls back to connection id (deterministic, not map
	// iteration order).
	if order[1] != "conn-far" || order[2] != "conn-no-est" {
		t.Fatalf("expected [conn-soon conn-far conn-no-est], got %v", order)
	}
}

// TestDueConnectionsByUrgency_NotDueSortsLast pins that a connection whose
// slot is not due in this tick never outranks one that is, regardless of
// reset urgency: urgency only orders visiting among connections already due.
func TestDueConnectionsByUrgency_NotDueSortsLast(t *testing.T) {
	dueSched := &Schedule{Enabled: true, Anchor: "09:30", Timezone: "UTC", WindowHours: 5, SlotsPerDay: 3}
	notDueSched := &Schedule{Enabled: true, Anchor: "03:00", Timezone: "UTC", WindowHours: 5, SlotsPerDay: 1}
	now := time.Date(2026, 3, 4, 9, 31, 0, 0, time.UTC)

	urgentWeekday := 4 // Thursday, within 48h, but its slot is not due.
	cfg := Config{
		Schedules: map[string]*Schedule{
			"conn-due":     dueSched,
			"conn-not-due": notDueSched,
		},
		ResetWeekdays: map[string]*int{
			"conn-not-due": &urgentWeekday,
		},
	}

	order := dueConnectionsByUrgency(cfg, now)
	if len(order) != 2 || order[0] != "conn-due" || order[1] != "conn-not-due" {
		t.Fatalf("expected due connection first regardless of urgency, got %v", order)
	}
}

// TestSchedulerPingsUrgentConnectionFirst is an end-to-end check through
// Tick: two due connections of the same provider, the one with the nearer
// estimated weekly reset is pinged first.
func TestSchedulerPingsUrgentConnectionFirst(t *testing.T) {
	sched := &Schedule{Enabled: true, Anchor: "09:30", Timezone: "UTC", WindowHours: 5, SlotsPerDay: 3}
	now := time.Date(2026, 3, 4, 9, 31, 0, 0, time.UTC) // Wednesday

	soonWeekday := 4 // Thursday: within 48h
	farWeekday := 1  // Monday: more than 48h out

	source := func(provider string) Config {
		if provider != "claude" {
			return Config{Connections: map[string]bool{}, Schedules: map[string]*Schedule{}}
		}
		return Config{
			Connections: map[string]bool{},
			Schedules: map[string]*Schedule{
				"conn-far":  sched,
				"conn-soon": sched,
			},
			ResetWeekdays: map[string]*int{
				"conn-far":  &farWeekday,
				"conn-soon": &soonWeekday,
			},
		}
	}

	var pingOrder []string
	s := NewScheduler(source, func(_ context.Context, provider, connID string) error {
		pingOrder = append(pingOrder, connID)
		return nil
	})
	s.Now = func() time.Time { return now }

	s.Tick(context.Background())

	if len(pingOrder) != 2 || pingOrder[0] != "conn-soon" {
		t.Fatalf("expected conn-soon pinged first, got order %v", pingOrder)
	}
}
