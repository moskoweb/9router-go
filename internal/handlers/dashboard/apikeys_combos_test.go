package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestApiKeyCombosRouteRoundTrip mirrors TestApiKeyModelsRouteRoundTrip: the
// combo allowlist is set, read back, narrowed (replace not append), then
// cleared back to allow-all — through the dashboard route, the shape the
// panel actually receives.
func TestApiKeyCombosRouteRoundTrip(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	router := setupTestRouter(repo)

	id, _ := createTestKey(t, router, "Buyer A")

	if got := keyComboAllowlist(t, router, id); len(got) != 0 {
		t.Fatalf("fresh key combo allowlist = %v, want empty (allow-all)", got)
	}

	want := []string{"combo-alpha", "combo-beta"}
	if code := putKeyCombos(t, router, id, map[string]any{"combos": want}); code != http.StatusOK {
		t.Fatalf("PUT /api/keys/{id}/combos = %d, want 200", code)
	}
	if got := keyComboAllowlist(t, router, id); !equalStrings(got, want) {
		t.Errorf("combo allowlist read back = %v, want %v", got, want)
	}

	narrower := []string{"combo-alpha"}
	if code := putKeyCombos(t, router, id, map[string]any{"combos": narrower}); code != http.StatusOK {
		t.Fatalf("PUT (narrower) = %d, want 200", code)
	}
	if got := keyComboAllowlist(t, router, id); !equalStrings(got, narrower) {
		t.Errorf("after narrowing = %v, want %v — the second PUT must replace, not append", got, narrower)
	}

	if code := putKeyCombos(t, router, id, map[string]any{"combos": []string{}}); code != http.StatusOK {
		t.Fatalf("PUT (clear) = %d, want 200", code)
	}
	if got := keyComboAllowlist(t, router, id); len(got) != 0 {
		t.Errorf("after clearing = %v, want empty (allow-all restored)", got)
	}
}

// TestApiKeyCombosRouteRejectsUnknownKey mirrors the models route's 404
// contract: a write for an unknown id must not be reported as success.
func TestApiKeyCombosRouteRejectsUnknownKey(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	router := setupTestRouter(repo)

	if code := putKeyCombos(t, router, "does-not-exist", map[string]any{"combos": []string{"combo-a"}}); code != http.StatusNotFound {
		t.Errorf("PUT to an unknown key = %d, want 404", code)
	}
}

func keyComboAllowlist(t *testing.T, router http.Handler, id string) []string {
	t.Helper()
	rec := doJSON(t, router, http.MethodGet, "/api/keys/"+id+"/combos", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/keys/%s/combos = %d: %s", id, rec.Code, rec.Body.String())
	}
	var raw struct {
		Combos []string `json:"combos"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal combos response: %v", err)
	}
	return raw.Combos
}

func putKeyCombos(t *testing.T, router http.Handler, id string, body map[string]any) int {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req := httptest.NewRequest(http.MethodPut, "/api/keys/"+id+"/combos", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec.Code
}
