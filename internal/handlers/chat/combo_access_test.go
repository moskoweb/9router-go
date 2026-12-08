package chat

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"9router/proxy/internal/models"
)

func TestComboAccess_FailClosedSemantics(t *testing.T) {
	d, repo, c := setupFailClosedTestDB(t)
	defer c()
	h := NewChatHandler(repo)

	t.Run("empty_allowlist_means_allow_all", func(t *testing.T) {
		if err := h.checkComboAccess(&models.APIKey{ID: "k-open"}, "any-combo"); err != nil {
			t.Fatalf("key without an allowlist must allow every combo, got %v", err)
		}
	})

	t.Run("empty_combo_name_is_noop", func(t *testing.T) {
		// Not a combo dispatch at all — must never be denied regardless of
		// whatever allowlist the key carries.
		if err := repo.SetAllowedCombos("k-single-model", []string{"combo-a"}); err != nil {
			t.Fatalf("set: %v", err)
		}
		if err := h.checkComboAccess(&models.APIKey{ID: "k-single-model"}, ""); err != nil {
			t.Fatalf("empty comboName must be a no-op, got %v", err)
		}
	})

	t.Run("nil_key_allows_everything", func(t *testing.T) {
		if err := h.checkComboAccess(nil, "combo-a"); err != nil {
			t.Fatalf("a route with no API-key middleware must allow every combo, got %v", err)
		}
	})

	t.Run("allowed_combo_passes", func(t *testing.T) {
		if err := repo.SetAllowedCombos("k-allow", []string{"combo-a", "combo-b"}); err != nil {
			t.Fatalf("set: %v", err)
		}
		if err := h.checkComboAccess(&models.APIKey{ID: "k-allow"}, "combo-a"); err != nil {
			t.Fatalf("combo-a must be allowed, got %v", err)
		}
	})

	t.Run("denied_combo_is_403", func(t *testing.T) {
		if err := repo.SetAllowedCombos("k-deny", []string{"combo-a"}); err != nil {
			t.Fatalf("set: %v", err)
		}
		err := h.checkComboAccess(&models.APIKey{ID: "k-deny"}, "combo-other")
		if err == nil || !IsComboNotAllowed(err) {
			t.Fatalf("want ErrComboNotAllowed, got %v", err)
		}
		rec := httptest.NewRecorder()
		writeComboAccessError(rec, err)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("want 403, got %d", rec.Code)
		}
		env := decodeErrorEnvelope(t, rec.Body.Bytes())
		if !strings.Contains(env.Error.Message, "combo-other") {
			t.Fatalf("want error.message to name the combo, got %q", env.Error.Message)
		}
	})

	t.Run("nil_repo_fails_closed_503", func(t *testing.T) {
		handlerNilRepo := &ChatHandler{Repo: nil}
		err := handlerNilRepo.checkComboAccess(&models.APIKey{ID: "k1"}, "combo-a")
		if err == nil || !IsPolicyUnavailable(err) {
			t.Fatalf("want ErrPolicyUnavailable on nil repo: %v", err)
		}
		rec := httptest.NewRecorder()
		writeComboAccessError(rec, err)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("want 503, got %d", rec.Code)
		}
	})

	t.Run("storage_error_fails_closed_503_never_open", func(t *testing.T) {
		d.Close()
		err := h.checkComboAccess(&models.APIKey{ID: "k-allow"}, "combo-other")
		if err == nil || !IsPolicyUnavailable(err) {
			t.Fatalf("a storage failure must deny (503), never silently allow: %v", err)
		}
	})
}

func TestComboAccess_EnforceComboAccessWritesResponse(t *testing.T) {
	_, repo, c := setupFailClosedTestDB(t)
	defer c()
	h := NewChatHandler(repo)

	if err := repo.SetAllowedCombos("k-deny", []string{"combo-a"}); err != nil {
		t.Fatalf("set: %v", err)
	}

	rec := httptest.NewRecorder()
	proceed := h.enforceComboAccess(rec, &models.APIKey{ID: "k-deny"}, "combo-other")
	if proceed {
		t.Fatal("enforceComboAccess must refuse to proceed for a denied combo")
	}
	if rec.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d", rec.Code)
	}

	rec2 := httptest.NewRecorder()
	proceed2 := h.enforceComboAccess(rec2, &models.APIKey{ID: "k-deny"}, "combo-a")
	if !proceed2 {
		t.Fatalf("enforceComboAccess must allow the permitted combo, body=%s", rec2.Body.String())
	}
}
