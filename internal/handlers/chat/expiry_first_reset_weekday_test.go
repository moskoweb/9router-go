package chat

import (
	"math"
	"testing"
	"time"

	"9router/proxy/internal/models"
)

// TestScoreExpiryFirstQuotas_ResetWeekdayFallback covers the resetWeekday
// fallback path end to end: ParseConnectionQuotaWindows fills in a weekly
// window's ResetAt from the connection's declared weekday only when the API
// reported none, and ScoreExpiryFirstQuotas then scores against that
// estimate exactly as it would a real API-reported reset.
func TestScoreExpiryFirstQuotas_ResetWeekdayFallback(t *testing.T) {
	t.Run("fills ResetAt from resetWeekday when API reported none", func(t *testing.T) {
		now := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC) // Wednesday
		friday := 5
		conn := &models.ProviderConnection{
			ID:           "conn-fallback",
			Data:         `{"quotas":{"weekly (7d)":{"remainingPercentage":40}}}`,
			ResetWeekday: &friday,
		}

		windows := ParseConnectionQuotaWindows(conn, now)
		if len(windows) != 1 {
			t.Fatalf("expected 1 quota window, got %d", len(windows))
		}
		if windows[0].ResetAt == nil {
			t.Fatal("expected ResetAt to be filled in from resetWeekday, got nil")
		}
		wantReset := EstimateWeeklyReset(friday, now)
		if !windows[0].ResetAt.Equal(wantReset) {
			t.Fatalf("expected estimated reset %s, got %s", wantReset, *windows[0].ResetAt)
		}

		score := ScoreExpiryFirstQuotas(windows, now)
		if score == nil {
			t.Fatal("expected a score")
		}
		wantHours := wantReset.Sub(now).Hours()
		wantScore := 0.4 / wantHours
		if math.Abs(*score-wantScore) > 1e-9 {
			t.Fatalf("expected score %f, got %f", wantScore, *score)
		}
	})

	t.Run("never overwrites a real API-reported ResetAt", func(t *testing.T) {
		now := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC) // Wednesday
		realReset := now.Add(10 * time.Hour)
		sunday := 0 // would estimate a very different reset if it were used
		conn := &models.ProviderConnection{
			ID:           "conn-real-reset",
			Data:         `{"quotas":{"weekly (7d)":{"remainingPercentage":40,"resetAt":"` + realReset.Format(time.RFC3339) + `"}}}`,
			ResetWeekday: &sunday,
		}

		windows := ParseConnectionQuotaWindows(conn, now)
		if len(windows) != 1 {
			t.Fatalf("expected 1 quota window, got %d", len(windows))
		}
		if windows[0].ResetAt == nil {
			t.Fatal("expected ResetAt to be the real reset, got nil")
		}
		if !windows[0].ResetAt.Equal(realReset) {
			t.Fatalf("resetWeekday fallback overwrote the real API reset: got %s, want %s", *windows[0].ResetAt, realReset)
		}

		score := ScoreExpiryFirstQuotas(windows, now)
		if score == nil {
			t.Fatal("expected a score")
		}
		wantScore := 0.4 / 10.0
		if math.Abs(*score-wantScore) > 1e-9 {
			t.Fatalf("expected score %f (from real reset), got %f", wantScore, *score)
		}
	})

	t.Run("no fallback applied when resetWeekday is nil", func(t *testing.T) {
		now := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)
		conn := &models.ProviderConnection{
			ID:   "conn-no-weekday",
			Data: `{"quotas":{"weekly (7d)":{"remainingPercentage":40}}}`,
			// ResetWeekday left nil.
		}

		windows := ParseConnectionQuotaWindows(conn, now)
		if len(windows) != 1 {
			t.Fatalf("expected 1 quota window, got %d", len(windows))
		}
		if windows[0].ResetAt != nil {
			t.Fatalf("expected no ResetAt without a declared resetWeekday, got %s", *windows[0].ResetAt)
		}

		// With no reset anywhere the score falls back to bare leftover.
		score := ScoreExpiryFirstQuotas(windows, now)
		if score == nil {
			t.Fatal("expected a score")
		}
		if math.Abs(*score-0.4) > 1e-9 {
			t.Fatalf("expected leftover score 0.4, got %f", *score)
		}
	})

	t.Run("fallback is not applied to a session (5h) window", func(t *testing.T) {
		now := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)
		friday := 5
		conn := &models.ProviderConnection{
			ID:           "conn-session-only",
			Data:         `{"quotas":{"session (5h)":{"remainingPercentage":40}}}`,
			ResetWeekday: &friday,
		}

		windows := ParseConnectionQuotaWindows(conn, now)
		if len(windows) != 1 {
			t.Fatalf("expected 1 quota window, got %d", len(windows))
		}
		if windows[0].ResetAt != nil {
			t.Fatalf("expected the session window to be left without a reset, got %s", *windows[0].ResetAt)
		}
	})
}
