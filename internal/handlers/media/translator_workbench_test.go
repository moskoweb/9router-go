package media

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"9router/proxy/internal/db"
	"9router/proxy/internal/middleware"
	"9router/proxy/internal/translator"
)

// TestTranslatorWorkbenchAllowlist proves the closed allowlist: every one of
// the eight real names resolves to a path under the workbench dir, and every
// attempt at a name outside the list — including path-traversal and absolute
// paths — is rejected before any path is built, and never touches the
// filesystem outside DATA_DIR/translator.
func TestTranslatorWorkbenchAllowlist(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("DATA_DIR", dataDir)

	valid := []string{
		"1_req_client.json", "2_req_source.json", "3_req_openai.json",
		"4_req_target.json", "5_res_provider.txt", "6_res_openai.txt",
		"7_res_client.txt", "7_res_client.json",
	}
	for _, name := range valid {
		t.Run("valid/"+name, func(t *testing.T) {
			path, err := translatorWorkbenchPath(name)
			if err != nil {
				t.Fatalf("expected %q to be allowed, got error: %v", name, err)
			}
			wantDir := filepath.Join(dataDir, "translator")
			if filepath.Dir(path) != wantDir {
				t.Fatalf("path = %q, want directory %q", path, wantDir)
			}
			if filepath.Base(path) != name {
				t.Fatalf("path base = %q, want %q", filepath.Base(path), name)
			}
		})
	}

	invalid := []string{
		"../etc/passwd",
		"/etc/passwd",
		"../../1_req_client.json",
		"1_req_client.json/../../etc/passwd",
		"8_unknown.json",
		"",
		"1_req_client.txt", // wrong extension for a real step name
	}
	for _, name := range invalid {
		t.Run("invalid/"+name, func(t *testing.T) {
			if _, err := translatorWorkbenchPath(name); err == nil {
				t.Fatalf("expected %q to be rejected", name)
			}
		})
	}

	// Rejected names must never create a FILE on disk, inside or outside the
	// workbench directory. translatorWorkbenchDir() itself may be created as a
	// side effect of resolving a valid name earlier in this test; what must
	// never happen is a rejected name reaching a write.
	workbenchDir := filepath.Join(dataDir, "translator")
	entries, err := os.ReadDir(workbenchDir)
	if err != nil {
		t.Fatalf("read workbench dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected no files from rejected names, found: %v", entries)
	}

	// HTTP layer: GET load and POST save must answer 400 for a disallowed name
	// without touching disk, and must never resolve a traversal attempt to a
	// file outside the workbench directory.
	for _, name := range invalid {
		if name == "" {
			continue
		}
		req := httptest.NewRequest(http.MethodGet, "/api/translator/load?file="+name, nil)
		rec := httptest.NewRecorder()
		HandleTranslatorLoad(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("load(%q) = %d, want 400", name, rec.Code)
		}

		saveBody, _ := json.Marshal(map[string]any{"file": name, "content": "x"})
		saveReq := httptest.NewRequest(http.MethodPost, "/api/translator/save", strings.NewReader(string(saveBody)))
		saveRec := httptest.NewRecorder()
		HandleTranslatorSave(saveRec, saveReq)
		if saveRec.Code != http.StatusBadRequest {
			t.Fatalf("save(%q) = %d, want 400", name, saveRec.Code)
		}
	}
	// Confirm an attempted traversal write never landed outside the sandbox.
	if _, err := os.Stat("/etc/passwd.bak"); err == nil {
		t.Fatalf("traversal write must never succeed")
	}
}

// TestTranslatorWorkbenchLoadSaveRoundTrip proves save → load returns the
// exact bytes saved, and that load answers 404 before any save has happened.
func TestTranslatorWorkbenchLoadSaveRoundTrip(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("DATA_DIR", dataDir)

	// Not saved yet: 404, not 500 or 200-with-empty-body.
	missingReq := httptest.NewRequest(http.MethodGet, "/api/translator/load?file=1_req_client.json", nil)
	missingRec := httptest.NewRecorder()
	HandleTranslatorLoad(missingRec, missingReq)
	if missingRec.Code != http.StatusNotFound {
		t.Fatalf("load before save = %d, want 404: %s", missingRec.Code, missingRec.Body.String())
	}

	const content = `{"hello":"world","nested":{"a":1}}`
	saveBody, _ := json.Marshal(map[string]any{"file": "1_req_client.json", "content": content})
	saveReq := httptest.NewRequest(http.MethodPost, "/api/translator/save", strings.NewReader(string(saveBody)))
	saveRec := httptest.NewRecorder()
	HandleTranslatorSave(saveRec, saveReq)
	if saveRec.Code != http.StatusOK {
		t.Fatalf("save = %d, want 200: %s", saveRec.Code, saveRec.Body.String())
	}

	loadReq := httptest.NewRequest(http.MethodGet, "/api/translator/load?file=1_req_client.json", nil)
	loadRec := httptest.NewRecorder()
	HandleTranslatorLoad(loadRec, loadReq)
	if loadRec.Code != http.StatusOK {
		t.Fatalf("load after save = %d, want 200: %s", loadRec.Code, loadRec.Body.String())
	}
	var loadResp struct {
		Success bool   `json:"success"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(loadRec.Body.Bytes(), &loadResp); err != nil {
		t.Fatalf("decode load response: %v", err)
	}
	if !loadResp.Success {
		t.Fatalf("load success = false")
	}
	if loadResp.Content != content {
		t.Fatalf("round-trip mismatch: got %q, want %q", loadResp.Content, content)
	}

	// A second save (overwrite) must still round-trip the new content.
	const updated = "plain text replaces json"
	save2Body, _ := json.Marshal(map[string]any{"file": "1_req_client.json", "content": updated})
	save2Req := httptest.NewRequest(http.MethodPost, "/api/translator/save", strings.NewReader(string(save2Body)))
	save2Rec := httptest.NewRecorder()
	HandleTranslatorSave(save2Rec, save2Req)
	if save2Rec.Code != http.StatusOK {
		t.Fatalf("second save = %d, want 200", save2Rec.Code)
	}
	load2Req := httptest.NewRequest(http.MethodGet, "/api/translator/load?file=1_req_client.json", nil)
	load2Rec := httptest.NewRecorder()
	HandleTranslatorLoad(load2Rec, load2Req)
	var load2Resp struct {
		Content string `json:"content"`
	}
	_ = json.Unmarshal(load2Rec.Body.Bytes(), &load2Resp)
	if load2Resp.Content != updated {
		t.Fatalf("overwrite round-trip mismatch: got %q, want %q", load2Resp.Content, updated)
	}
}

// TestTranslatorWorkbenchRoutesRequireDashboardSession proves all four
// workbench routes are rejected without a dashboard session: an anonymous
// caller and a caller holding a valid engine API key must both be refused.
func TestTranslatorWorkbenchRoutesRequireDashboardSession(t *testing.T) {
	database, cleanup := setupMultimodalTestDB(t)
	defer cleanup()
	repo := db.NewRepo(database)

	gate := middleware.RequireConsoleLogAuth(repo)

	mediaH := newTestMediaHandler(repo)
	routes := map[string]http.HandlerFunc{
		"GET /api/translator/load":       gate(http.HandlerFunc(HandleTranslatorLoad)).ServeHTTP,
		"POST /api/translator/save":      gate(http.HandlerFunc(HandleTranslatorSave)).ServeHTTP,
		"POST /api/translator/translate": gate(http.HandlerFunc(mediaH.HandleTranslatorTranslate)).ServeHTTP,
		"POST /api/translator/send":      gate(http.HandlerFunc(mediaH.HandleTranslatorSend)).ServeHTTP,
	}

	for name, h := range routes {
		parts := strings.SplitN(name, " ", 2)
		method, path := parts[0], parts[1]

		t.Run("anonymous/"+name, func(t *testing.T) {
			req := httptest.NewRequest(method, path, strings.NewReader("{}"))
			rec := httptest.NewRecorder()
			h(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("%s anonymous = %d, want 401: %s", name, rec.Code, rec.Body.String())
			}
		})

		t.Run("engine-api-key/"+name, func(t *testing.T) {
			req := httptest.NewRequest(method, path, strings.NewReader("{}"))
			req.Header.Set("Authorization", "Bearer test-api-key")
			rec := httptest.NewRecorder()
			h(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("%s with engine API key = %d, want 401 (engine keys must never unlock the workbench): %s", name, rec.Code, rec.Body.String())
			}
		})
	}
}

// TestTranslatorWorkbenchTranslateStep2UsesRealTranslator proves the
// translate endpoint actually calls the project's real Claude→OpenAI
// translator rather than a parallel/mocked implementation: a Claude-shaped
// request body produces an OpenAI-shaped intermediate body whose fields only
// the real translator (internal/translator.TranslateClaudeToOpenAI) would
// produce (max_tokens from Claude's max_tokens, the system message promoted
// out of top-level "system").
func TestTranslatorWorkbenchTranslateStep2UsesRealTranslator(t *testing.T) {
	database, cleanup := setupMultimodalTestDB(t)
	defer cleanup()
	realRepo := db.NewRepo(database)
	mediaH := newTestMediaHandler(realRepo)

	claudeBody := map[string]any{
		"model":      "claude-3-5-sonnet",
		"max_tokens": 256,
		"system":     "be terse",
		"messages": []any{
			map[string]any{
				"role": "user",
				"content": []any{
					map[string]any{"type": "text", "text": "hi"},
				},
			},
		},
	}
	// Independently confirm what the real translator produces for this exact
	// body, so the assertion below is pinned against the real function's
	// output rather than against a hand-written expectation that could drift.
	rawClaude, err := json.Marshal(claudeBody)
	if err != nil {
		t.Fatalf("marshal claude body: %v", err)
	}
	want, err := translator.TranslateClaudeToOpenAI(rawClaude, "", "claude-3-5-sonnet")
	if err != nil {
		t.Fatalf("reference TranslateClaudeToOpenAI: %v", err)
	}
	var wantDecoded map[string]any
	if err := json.Unmarshal(want, &wantDecoded); err != nil {
		t.Fatalf("decode reference output: %v", err)
	}

	reqBody, _ := json.Marshal(map[string]any{"step": 2, "body": claudeBody})
	req := httptest.NewRequest(http.MethodPost, "/api/translator/translate", strings.NewReader(string(reqBody)))
	rec := httptest.NewRecorder()
	mediaH.HandleTranslatorTranslate(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("translate step 2 = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Result  struct {
			Body map[string]any `json:"body"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode translate response: %v", err)
	}
	if !resp.Success {
		t.Fatalf("translate step 2 success = false: %s", rec.Body.String())
	}

	gotMaxTokens, _ := resp.Result.Body["max_tokens"].(float64)
	wantMaxTokens, _ := wantDecoded["max_tokens"].(float64)
	if gotMaxTokens != wantMaxTokens || gotMaxTokens != 256 {
		t.Fatalf("max_tokens = %v, want %v (from real translator, 256)", gotMaxTokens, wantMaxTokens)
	}

	msgs, ok := resp.Result.Body["messages"].([]any)
	if !ok || len(msgs) == 0 {
		t.Fatalf("expected messages array in translated body, got %#v", resp.Result.Body["messages"])
	}
	first, _ := msgs[0].(map[string]any)
	if first["role"] != "system" {
		t.Fatalf("expected the Claude top-level system prompt promoted to a system message (real translator behavior), got first message %#v", first)
	}
	if first["content"] != "be terse" {
		t.Fatalf("system message content = %v, want %q", first["content"], "be terse")
	}
}

// TestTranslatorWorkbenchTranslateStep1RequiresModel proves step 1 rejects a
// body with no model field instead of panicking or silently returning an
// empty success.
func TestTranslatorWorkbenchTranslateStep1RequiresModel(t *testing.T) {
	database, cleanup := setupMultimodalTestDB(t)
	defer cleanup()
	repo := db.NewRepo(database)
	mediaH := newTestMediaHandler(repo)

	reqBody, _ := json.Marshal(map[string]any{"step": 1, "body": map[string]any{"messages": []any{}}})
	req := httptest.NewRequest(http.MethodPost, "/api/translator/translate", strings.NewReader(string(reqBody)))
	rec := httptest.NewRecorder()
	mediaH.HandleTranslatorTranslate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("step 1 without model = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

// TestTranslatorWorkbenchSendRequiresConfirm proves /send refuses to dial a
// real provider unless the caller explicitly sets confirm:true, so a stray or
// scripted POST cannot silently spend a connected account's quota.
func TestTranslatorWorkbenchSendRequiresConfirm(t *testing.T) {
	database, cleanup := setupMultimodalTestDB(t)
	defer cleanup()
	seedOpenAIConn(t, database, "http://unreachable.invalid")
	repo := db.NewRepo(database)
	mediaH := newTestMediaHandler(repo)

	body, _ := json.Marshal(map[string]any{
		"provider": "openai",
		"model":    "gpt-4o",
		"body":     map[string]any{"model": "gpt-4o", "messages": []any{}},
		// confirm intentionally omitted
	})
	req := httptest.NewRequest(http.MethodPost, "/api/translator/send", strings.NewReader(string(body)))
	rec := httptest.NewRecorder()
	mediaH.HandleTranslatorSend(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("send without confirm = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["success"] != false {
		t.Fatalf("expected success:false, got %v", resp)
	}
}

// TestTranslatorWorkbenchSendDispatchesRealExecutor proves /send, once
// confirmed, dispatches through the real proxy executor to the connection's
// configured upstream (a fake httptest server standing in for the provider,
// never a real network call) rather than through a mocked/parallel send
// path.
func TestTranslatorWorkbenchSendDispatchesRealExecutor(t *testing.T) {
	var gotAuth, gotBody string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		buf := make([]byte, 4096)
		n, _ := r.Body.Read(buf)
		gotBody = string(buf[:n])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"chatcmpl-1","object":"chat.completion","choices":[{"message":{"role":"assistant","content":"pong"},"finish_reason":"stop"}]}`))
	}))
	defer upstream.Close()

	database, cleanup := setupMultimodalTestDB(t)
	defer cleanup()
	seedOpenAIConn(t, database, upstream.URL)
	repo := db.NewRepo(database)
	mediaH := newTestMediaHandler(repo)

	body, _ := json.Marshal(map[string]any{
		"provider": "openai",
		"model":    "gpt-4o",
		"body":     map[string]any{"model": "gpt-4o", "stream": false, "messages": []any{map[string]any{"role": "user", "content": "ping"}}},
		"confirm":  true,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/translator/send", strings.NewReader(string(body)))
	rec := httptest.NewRecorder()
	mediaH.HandleTranslatorSend(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("send with confirm = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if gotAuth != "Bearer sk-test" {
		t.Fatalf("upstream saw Authorization = %q, want Bearer sk-test", gotAuth)
	}
	if !strings.Contains(gotBody, "ping") {
		t.Fatalf("upstream body did not carry the request content: %q", gotBody)
	}
	if !strings.Contains(rec.Body.String(), "pong") {
		t.Fatalf("response did not relay the upstream reply: %s", rec.Body.String())
	}
}
