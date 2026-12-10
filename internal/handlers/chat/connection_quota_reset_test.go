package chat

import (
	"slices"
	"testing"
	"time"

	"9router/proxy/internal/models"
)

func TestWeeklyConnectionOrderWrapsToNextReset(t *testing.T) {
	monday, wednesday, friday := int(time.Monday), int(time.Wednesday), int(time.Friday)
	for _, tt := range []struct {
		day  int
		want []string
	}{
		{6, []string{"1", "2", "3"}},  // Sunday
		{10, []string{"3", "1", "2"}}, // Thursday
	} {
		conns := []*models.ProviderConnection{
			{ID: "3", ResetWeekday: &friday},
			{ID: "2", ResetWeekday: &wednesday},
			{ID: "1", ResetWeekday: &monday},
		}
		now := time.Date(2026, time.December, tt.day, 10, 0, 0, 0, time.UTC)
		SortConnectionsByQuota(conns, "sevenDay:reset", now)
		for i, c := range conns {
			if c.ID != tt.want[i] {
				t.Fatalf("%s: order %s, %s, %s; want %v", now.Weekday(), conns[0].ID, conns[1].ID, conns[2].ID, tt.want)
			}
		}
	}
}

func TestSessionRoutingUsesDashboardQuotaAndPutsExhaustedLast(t *testing.T) {
	now := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)
	conns := []*models.ProviderConnection{
		{ID: t.Name() + "-unknown"},
		{ID: t.Name() + "-late"},
		{ID: t.Name() + "-soon"},
		{ID: t.Name() + "-spent"},
	}
	for _, row := range []struct {
		index     int
		reset     time.Duration
		remaining float64
	}{
		{1, 4 * time.Hour, 10},
		{2, 2 * time.Hour, 90},
		{3, time.Hour, 0},
	} {
		RememberConnectionQuotaResets(conns[row.index].ID, "claude", map[string]any{"session": map[string]any{
			"remainingPercentage": row.remaining,
			"resetAt":             now.Add(row.reset).Format(time.RFC3339),
		}}, now)
	}
	unknown, late, soon, spent := conns[0], conns[1], conns[2], conns[3]
	for _, tt := range []struct {
		mode string
		want []*models.ProviderConnection
	}{
		{"fiveHour:reset", []*models.ProviderConnection{soon, late, unknown, spent}},
		{"fiveHour:reset-desc", []*models.ProviderConnection{late, soon, unknown, spent}},
		{"fiveHour:desc", []*models.ProviderConnection{soon, late, spent, unknown}},
		{"fiveHour:asc", []*models.ProviderConnection{spent, late, soon, unknown}},
	} {
		got := slices.Clone(conns)
		SortConnectionsByQuota(got, tt.mode, now)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: order = %s, %s, %s, %s", tt.mode, got[0].ID, got[1].ID, got[2].ID, got[3].ID)
		}
	}
}
