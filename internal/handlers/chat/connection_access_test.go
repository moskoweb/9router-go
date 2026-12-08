package chat

import (
	"testing"

	"9router/proxy/internal/models"
)

func connTestFixture(ids ...string) []*models.ProviderConnection {
	out := make([]*models.ProviderConnection, 0, len(ids))
	for _, id := range ids {
		out = append(out, &models.ProviderConnection{ID: id, Provider: "openai", IsActive: 1})
	}
	return out
}

func TestConnectionAccess_FilterConnectionsByAccess(t *testing.T) {
	_, repo, c := setupFailClosedTestDB(t)
	defer c()
	h := NewChatHandler(repo)

	conns := connTestFixture("connA", "connB", "connC")

	t.Run("empty_allowlist_means_allow_all", func(t *testing.T) {
		got, err := h.filterConnectionsByAccess(&models.APIKey{ID: "k-open"}, conns)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != len(conns) {
			t.Fatalf("a key without a connection allowlist must see every connection: got %d, want %d", len(got), len(conns))
		}
	})

	t.Run("nil_key_allows_everything", func(t *testing.T) {
		got, err := h.filterConnectionsByAccess(nil, conns)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != len(conns) {
			t.Fatalf("a route with no API-key middleware must see every connection: got %d, want %d", len(got), len(conns))
		}
	})

	t.Run("restricted_key_never_sees_the_other_connection", func(t *testing.T) {
		if err := repo.SetAllowedConnections("k-scoped", []string{"connA"}); err != nil {
			t.Fatalf("set: %v", err)
		}
		got, err := h.filterConnectionsByAccess(&models.APIKey{ID: "k-scoped"}, conns)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].ID != "connA" {
			t.Fatalf("a key scoped to connA must see only connA, got %v", connIDsOf(got))
		}
		for _, id := range connIDsOf(got) {
			if id == "connB" || id == "connC" {
				t.Fatalf("connB/connC must never reach a key scoped to connA, got %v", connIDsOf(got))
			}
		}
	})

	t.Run("nil_repo_fails_closed_to_empty", func(t *testing.T) {
		handlerNilRepo := &ChatHandler{Repo: nil}
		got, err := handlerNilRepo.filterConnectionsByAccess(&models.APIKey{ID: "k1"}, conns)
		if err == nil || !IsPolicyUnavailable(err) {
			t.Fatalf("want ErrPolicyUnavailable on nil repo: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("a storage failure must return an EMPTY list, never the unfiltered one: got %v", connIDsOf(got))
		}
	})
}

func TestConnectionAccess_StorageErrorFailsClosedNeverOpen(t *testing.T) {
	d, repo, c := setupFailClosedTestDB(t)
	defer c()
	h := NewChatHandler(repo)

	conns := connTestFixture("connA", "connB")
	d.Close()

	got, err := h.filterConnectionsByAccess(&models.APIKey{ID: "k1"}, conns)
	if err == nil || !IsPolicyUnavailable(err) {
		t.Fatalf("a storage failure must deny (503-equivalent), never silently allow: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("fail-closed must return an EMPTY list, not the full connection set: got %v", connIDsOf(got))
	}
}

func connIDsOf(conns []*models.ProviderConnection) []string {
	out := make([]string, 0, len(conns))
	for _, c := range conns {
		if c != nil {
			out = append(out, c.ID)
		}
	}
	return out
}
