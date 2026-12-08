package dashboard

import (
	"context"
	"strconv"
	"testing"

	"9router/proxy/internal/db"
)

// seedQuotaSortConnections creates three "claude" oauth connections (usage-
// eligible, same provider so the quota sort is the only thing that can
// reorder them) with distinct five-hour and seven-day remaining fractions:
//
//	c-low:  5h=20% remaining, 7d=80% remaining
//	c-mid:  5h=50% remaining, 7d=50% remaining
//	c-high: 5h=90% remaining, 7d=10% remaining
func seedQuotaSortConnections(t *testing.T, repo *db.Repo) {
	t.Helper()
	seed := []struct {
		id                 string
		fiveHour, sevenDay int
		priority           int
	}{
		{"c-low", 20, 80, 1},
		{"c-mid", 50, 50, 2},
		{"c-high", 90, 10, 3},
	}
	for _, s := range seed {
		p := s.priority
		data := `{"apiKey":"sk-test","quotas":{"session (5h)":{"remainingPercentage":` +
			strconv.Itoa(s.fiveHour) + `},"weekly (7d)":{"remainingPercentage":` + strconv.Itoa(s.sevenDay) + `}}}`
		if err := repo.CreateProviderConnectionFull(context.Background(), s.id, "claude", "oauth", s.id, &p, data); err != nil {
			t.Fatalf("seed %s: %v", s.id, err)
		}
	}
}

func connIDOrder(t *testing.T, out map[string]any) []string {
	t.Helper()
	conns, _ := out["connections"].([]any)
	ids := make([]string, 0, len(conns))
	for _, c := range conns {
		m, ok := c.(map[string]any)
		if !ok {
			continue
		}
		id, _ := m["id"].(string)
		ids = append(ids, id)
	}
	return ids
}

func TestHandleGetProvidersClient_QuotaSort_FiveHour(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	h := NewDashboardHandler(repo)
	seedQuotaSortConnections(t, repo)
	r := setupProvidersClientRouter(h)

	t.Run("ascending: closest to exhausted (c-low, 20%) first", func(t *testing.T) {
		out := getProvidersClient(t, r, "?sort=fiveHour:asc")
		got := connIDOrder(t, out)
		want := []string{"c-low", "c-mid", "c-high"}
		assertOrderEqual(t, want, got)
	})

	t.Run("descending: most headroom (c-high, 90%) first", func(t *testing.T) {
		out := getProvidersClient(t, r, "?sort=fiveHour:desc")
		got := connIDOrder(t, out)
		want := []string{"c-high", "c-mid", "c-low"}
		assertOrderEqual(t, want, got)
	})
}

func TestHandleGetProvidersClient_QuotaSort_SevenDay(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	h := NewDashboardHandler(repo)
	seedQuotaSortConnections(t, repo)
	r := setupProvidersClientRouter(h)

	t.Run("ascending: closest to exhausted (c-high, 10%) first", func(t *testing.T) {
		out := getProvidersClient(t, r, "?sort=sevenDay:asc")
		got := connIDOrder(t, out)
		want := []string{"c-high", "c-mid", "c-low"}
		assertOrderEqual(t, want, got)
	})

	t.Run("descending: most headroom (c-low, 80%) first", func(t *testing.T) {
		out := getProvidersClient(t, r, "?sort=sevenDay:desc")
		got := connIDOrder(t, out)
		want := []string{"c-low", "c-mid", "c-high"}
		assertOrderEqual(t, want, got)
	})
}

func TestHandleGetProvidersClient_QuotaSort_UnmatchedConnectionsSortLast(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	h := NewDashboardHandler(repo)
	seedQuotaSortConnections(t, repo)
	// A connection reporting no quota data at all for either window.
	p := 4
	if err := repo.CreateProviderConnectionFull(context.Background(), "c-no-quota", "claude", "oauth", "c-no-quota", &p, `{"apiKey":"sk-x"}`); err != nil {
		t.Fatalf("seed c-no-quota: %v", err)
	}
	r := setupProvidersClientRouter(h)

	for _, sortMode := range []string{"?sort=fiveHour:asc", "?sort=fiveHour:desc"} {
		out := getProvidersClient(t, r, sortMode+"&pageSize=10")
		got := connIDOrder(t, out)
		if len(got) == 0 || got[len(got)-1] != "c-no-quota" {
			t.Fatalf("%s: expected c-no-quota last, got order %v", sortMode, got)
		}
	}
}

func assertOrderEqual(t *testing.T, want, got []string) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("expected order %v, got %v", want, got)
	}
	for i := range want {
		if want[i] != got[i] {
			t.Fatalf("expected order %v, got %v", want, got)
		}
	}
}
