package chat

import (
	"testing"
	"time"
)

// TestEstimateWeeklyReset covers the documented contract: next occurrence of
// the declared weekday, noon UTC anchor, "today" counts only before the noon
// cutoff, every day of the week, and a year boundary.
func TestEstimateWeeklyReset(t *testing.T) {
	tests := []struct {
		name    string
		weekday int
		now     time.Time
		want    time.Time
	}{
		{
			// now is Wednesday 08:00 UTC; weekday=Wednesday(3) and it is still
			// before the noon cutoff, so "today" is returned.
			name:    "today, before noon cutoff, not yet passed",
			weekday: 3,
			now:     time.Date(2026, 3, 4, 8, 0, 0, 0, time.UTC), // Wed
			want:    time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC),
		},
		{
			// now is Wednesday 15:00 UTC; weekday=Wednesday(3) but noon has
			// already passed, so the estimate rolls to next Wednesday.
			name:    "today, already passed noon, rolls to next week",
			weekday: 3,
			now:     time.Date(2026, 3, 4, 15, 0, 0, 0, time.UTC), // Wed
			want:    time.Date(2026, 3, 11, 12, 0, 0, 0, time.UTC),
		},
		{
			name:    "sunday (0)",
			weekday: 0,
			now:     time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC), // Wed
			want:    time.Date(2026, 3, 8, 12, 0, 0, 0, time.UTC),
		},
		{
			name:    "monday (1)",
			weekday: 1,
			now:     time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC), // Wed
			want:    time.Date(2026, 3, 9, 12, 0, 0, 0, time.UTC),
		},
		{
			name:    "tuesday (2)",
			weekday: 2,
			now:     time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC), // Wed
			want:    time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC),
		},
		{
			name:    "thursday (4)",
			weekday: 4,
			now:     time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC), // Wed
			want:    time.Date(2026, 3, 5, 12, 0, 0, 0, time.UTC),
		},
		{
			name:    "friday (5)",
			weekday: 5,
			now:     time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC), // Wed
			want:    time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC),
		},
		{
			name:    "saturday (6)",
			weekday: 6,
			now:     time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC), // Wed
			want:    time.Date(2026, 3, 7, 12, 0, 0, 0, time.UTC),
		},
		{
			// Dec 30 2026 is a Wednesday; requesting Friday(5) crosses into
			// January 2027.
			name:    "year boundary",
			weekday: 5,
			now:     time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC), // Wed
			want:    time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC),
		},
		{
			// Same weekday, exactly at the noon cutoff instant: not strictly
			// after now, so it must roll to next week.
			name:    "exact noon cutoff rolls to next week",
			weekday: 3,
			now:     time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC), // Wed noon
			want:    time.Date(2026, 3, 11, 12, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EstimateWeeklyReset(tt.weekday, tt.now)
			if !got.Equal(tt.want) {
				t.Fatalf("EstimateWeeklyReset(%d, %s) = %s, want %s", tt.weekday, tt.now, got, tt.want)
			}
		})
	}
}
