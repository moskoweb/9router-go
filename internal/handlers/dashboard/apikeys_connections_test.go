package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestApiKeyConnectionsRouteRoundTrip mirrors TestApiKeyModelsRouteRoundTrip
// for the connection (account) allowlist, the finest-grained of the three
// per-key access axes.
func TestApiKeyConnectionsRouteRoundTrip(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	router := setupTestRouter(repo)

	id, _ := createTestKey(t, router, "Buyer A")

	if got := keyConnectionAllowlist(t, router, id); len(got) != 0 {
		t.Fatalf("fresh key connection allowlist = %v, want empty (allow-all)", got)
	}

	want := []string{"conn-a", "conn-b"}
	if code := putKeyConnections(t, router, id, map[string]any{"connections": want}); code != http.StatusOK {
		t.Fatalf("PUT /api/keys/{id}/connections = %d, want 200", code)
	}
	if got := keyConnectionAllowlist(t, router, id); !equalStrings(got, want) {
		t.Errorf("connection allowlist read back = %v, want %v", got, want)
	}

	narrower := []string{"conn-a"}
	if code := putKeyConnections(t, router, id, map[string]any{"connections": narrower}); code != http.StatusOK {
		t.Fatalf("PUT (narrower) = %d, want 200", code)
	}
	if got := keyConnectionAllowlist(t, router, id); !equalStrings(got, narrower) {
		t.Errorf("after narrowing = %v, want %v — the second PUT must replace, not append", got, narrower)
	}

	if code := putKeyConnections(t, router, id, map[string]any{"connections": []string{}}); code != http.StatusOK {
		t.Fatalf("PUT (clear) = %d, want 200", code)
	}
	if got := keyConnectionAllowlist(t, router, id); len(got) != 0 {
		t.Errorf("after clearing = %v, want empty (allow-all restored)", got)
	}
}

// TestApiKeyConnectionsRouteRejectsUnknownKey mirrors the models route's 404
// contract.
func TestApiKeyConnectionsRouteRejectsUnknownKey(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	router := setupTestRouter(repo)

	if code := putKeyConnections(t, router, "does-not-exist", map[string]any{"connections": []string{"conn-a"}}); code != http.StatusNotFound {
		t.Errorf("PUT to an unknown key = %d, want 404", code)
	}
}

func keyConnectionAllowlist(t *testing.T, router http.Handler, id string) []string {
	t.Helper()
	rec := doJSON(t, router, http.MethodGet, "/api/keys/"+id+"/connections", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/keys/%s/connections = %d: %s", id, rec.Code, rec.Body.String())
	}
	var raw struct {
		Connections []string `json:"connections"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal connections response: %v", err)
	}
	return raw.Connections
}

func putKeyConnections(t *testing.T, router http.Handler, id string, body map[string]any) int {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req := httptest.NewRequest(http.MethodPut, "/api/keys/"+id+"/connections", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec.Code
}
