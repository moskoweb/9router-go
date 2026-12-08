// Package media: the Translator Workbench debug endpoints.
//
// Upstream port: src/app/api/translator/{load,save,translate,send}/route.js
// and the console-log viewer already ported in internal/handlers/consolelog.go.
// This is a developer debug tool, not a client-facing feature: it lets an
// operator inspect and hand-edit the seven intermediate files a
// request/response translation would normally only exist as inside one
// process, then replay a step. It is never reached by engine traffic.
//
// Storage: upstream wrote these files under process.cwd()/logs/translator,
// which only made sense for a single Next.js process started from a fixed
// working directory. This gateway already centralizes all operator state
// under DATA_DIR (internal/config.ResolveDataDir), so the workbench's eight
// files live under DATA_DIR/translator instead — consistent with
// DATA_DIR/uploads (dashboard logo) and every other on-disk feature.
package media

import (
	"bytes"
	"context"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"

	"9router/proxy/internal/atomicfile"
	"9router/proxy/internal/config"
	"9router/proxy/internal/constants"
	"9router/proxy/internal/handlers/chat"
	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/providers"
	"9router/proxy/internal/proxy/executor"
	"9router/proxy/internal/translator"
)

// translatorWorkbenchFiles is the CLOSED allowlist of file names the
// load/save/translate/send endpoints may ever read or write. It is the exact
// upstream set (route.js allowedFiles) — any other value is refused with 400
// before a path is ever built, which is the point: a client-supplied file
// name must never reach filepath.Join as anything but one of these eight
// literal strings.
var translatorWorkbenchFiles = map[string]bool{
	"1_req_client.json":  true,
	"2_req_source.json":  true,
	"3_req_openai.json":  true,
	"4_req_target.json":  true,
	"5_res_provider.txt": true,
	"6_res_openai.txt":   true,
	"7_res_client.txt":   true,
	"7_res_client.json":  true,
}

// translatorWorkbenchDirName is the DATA_DIR subdirectory holding the eight
// workbench files.
const translatorWorkbenchDirName = "translator"

// translatorWorkbenchDir returns DATA_DIR/translator, creating it on first
// use. Same pattern as logoDir() in dashboard/logo_upload.go.
func translatorWorkbenchDir() (string, error) {
	dir := filepath.Join(config.ResolveDataDir(), translatorWorkbenchDirName)
	if err := os.MkdirAll(dir, constants.FilePermDir); err != nil {
		return "", err
	}
	return dir, nil
}

// translatorWorkbenchPath validates name against the closed allowlist and
// returns the file's on-disk path. This is the ONLY place a workbench file
// name becomes a path: every handler below calls through here rather than
// joining a path itself, so there is exactly one choke point to audit.
//
// The allowlist check happens before anything that could be influenced by the
// value's shape (no TrimPrefix, no Clean, no "does it look like a path"
// heuristic) — an exact map lookup either matches one of the eight literal
// names or it does not. That refuses "../etc/passwd", "/etc/passwd", and a
// name merely absent from the list in the same branch, which is defense in
// depth beyond relying on the allowlist alone: even if a future edit replaced
// the map with a prefix or suffix check, the "exact equality first" shape
// here is what a reviewer is meant to preserve.
func translatorWorkbenchPath(name string) (string, error) {
	if !translatorWorkbenchFiles[name] {
		return "", fmt.Errorf("invalid file name")
	}
	dir, err := translatorWorkbenchDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// HandleTranslatorLoad handles GET /api/translator/load?file=<name>.
func HandleTranslatorLoad(w http.ResponseWriter, r *http.Request) {
	file := r.URL.Query().Get("file")
	if file == "" {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "File parameter required"})
		return
	}
	path, err := translatorWorkbenchPath(file)
	if err != nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "Invalid file name"})
		return
	}
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			handlerutil.WriteJSON(w, http.StatusNotFound, map[string]any{"success": false, "error": "File not found"})
			return
		}
		handlerutil.WriteJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": err.Error()})
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"success": true, "content": string(content)})
}

type translatorSaveRequest struct {
	File    string `json:"file"`
	Content string `json:"content"`
}

// HandleTranslatorSave handles POST /api/translator/save.
// Body: {"file": "<name>", "content": "<string>"}. The write is atomic (temp
// file in the same directory, then rename) via internal/atomicfile, so a
// crash mid-write never leaves a half-written workbench file behind.
func HandleTranslatorSave(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "failed to read body"})
		return
	}
	defer func() { _ = r.Body.Close() }()

	var req translatorSaveRequest
	if err := json.Unmarshal(body, &req); err != nil || req.File == "" {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "File and content required"})
		return
	}
	path, err := translatorWorkbenchPath(req.File)
	if err != nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "Invalid file name"})
		return
	}
	if werr := atomicfile.WriteFile(path, []byte(req.Content), constants.FilePermFile); werr != nil {
		handlerutil.WriteJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": werr.Error()})
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
}

// translatorTranslateRequest mirrors upstream's {step, body}. step picks
// which half of the pipeline runs (1: detect provider/format, 2: client/source
// → OpenAI intermediate, 3: OpenAI intermediate → target + URL/headers).
type translatorTranslateRequest struct {
	Step int            `json:"step"`
	Body map[string]any `json:"body"`
}

// HandleTranslatorTranslate handles POST /api/translator/translate.
//
// It reuses the project's real translator package for every conversion
// (internal/translator) and the real model/provider resolver
// (ChatHandler.ResolveModel) for step 1 — there is no parallel translation
// implementation here, only the plumbing that drives the existing one from
// the workbench's three-step UI contract.
func (h *MediaHandler) HandleTranslatorTranslate(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err != nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "failed to read body"})
		return
	}
	defer func() { _ = r.Body.Close() }()

	var req translatorTranslateRequest
	if err := json.Unmarshal(body, &req); err != nil || req.Step == 0 || req.Body == nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "Step and body required"})
		return
	}

	switch req.Step {
	case 1:
		h.translatorStep1Detect(w, r.Context(), req.Body)
	case 2:
		h.translatorStep2ToOpenAI(w, req.Body)
	case 3:
		h.translatorStep3ToTarget(w, r.Context(), req.Body)
	default:
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "Invalid step (1-3)"})
	}
}

// translatorStep1Detect resolves provider/model from the client body's model
// field and reports the source/target wire format — the "src/dst/provider/
// model" badges the workbench page shows next to each file.
func (h *MediaHandler) translatorStep1Detect(w http.ResponseWriter, ctx context.Context, clientBody map[string]any) {
	modelStr, _ := clientBody["model"].(string)
	if modelStr == "" {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "model field required"})
		return
	}
	if h.ChatH == nil {
		handlerutil.WriteJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": "chat handler unavailable"})
		return
	}
	info, err := h.ChatH.ResolveModel(ctx, modelStr)
	if err != nil || info == nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": fmt.Sprintf("could not resolve model: %v", err)})
		return
	}
	sourceFormat := detectBodyFormat(clientBody)
	targetFormat := targetFormatForProvider(info.Provider)
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"result": map[string]any{
			"provider":     info.Provider,
			"model":        info.Model,
			"sourceFormat": sourceFormat,
			"targetFormat": targetFormat,
		},
	})
}

// translatorStep2ToOpenAI converts the client/source body into the OpenAI
// intermediate shape (3_req_openai.json). The source format is detected from
// the body's own fields, same as step 1.
func (h *MediaHandler) translatorStep2ToOpenAI(w http.ResponseWriter, clientBody map[string]any) {
	raw, err := json.Marshal(clientBody)
	if err != nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": err.Error()})
		return
	}
	sourceFormat := detectBodyFormat(clientBody)
	var openaiBody []byte
	switch sourceFormat {
	case providers.FormatClaude:
		modelStr, _ := clientBody["model"].(string)
		openaiBody, err = translator.TranslateClaudeToOpenAI(raw, "", modelStr)
	case providers.FormatGemini:
		modelStr, _ := clientBody["model"].(string)
		streamVal, _ := clientBody["stream"].(bool)
		openaiBody, err = translator.GeminiClientToChatRequest(raw, modelStr, streamVal)
	default:
		// Already OpenAI-shaped: pass the body through unchanged, matching
		// upstream translateRequest(source, OPENAI) being a no-op for an
		// OpenAI source.
		openaiBody = raw
	}
	if err != nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": err.Error()})
		return
	}
	var decoded map[string]any
	if uerr := json.Unmarshal(openaiBody, &decoded); uerr != nil {
		handlerutil.WriteJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": uerr.Error()})
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"success": true, "result": map[string]any{"body": decoded}})
}

// translatorStep3ToTarget converts the OpenAI intermediate body into the
// target provider's wire format and reports the URL the chat lane would dial.
// provider/model are read from the request body (the workbench page embeds
// them from step 1's result).
func (h *MediaHandler) translatorStep3ToTarget(w http.ResponseWriter, ctx context.Context, openaiBody map[string]any) {
	provider, _ := openaiBody["provider"].(string)
	modelStr, _ := openaiBody["model"].(string)
	if provider == "" || modelStr == "" {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "provider and model required"})
		return
	}
	delete(openaiBody, "provider")
	delete(openaiBody, "model")
	openaiBody["model"] = modelStr
	raw, err := json.Marshal(openaiBody)
	if err != nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": err.Error()})
		return
	}

	if h.ChatH == nil || h.ChatH.Repo == nil {
		handlerutil.WriteJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": "repository unavailable"})
		return
	}
	_, connData, err := h.ChatH.GetBestConnectionWithContext(ctx, provider, "", nil, modelStr)
	if err != nil || connData == nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": mediaConnectionError(err, provider)})
		return
	}
	cfg, err := h.ChatH.GetProviderConfig(provider, connData)
	if err != nil || cfg == nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": fmt.Sprintf("no provider config for %s: %v", provider, err)})
		return
	}

	targetFormat := targetFormatForProvider(provider)
	targetBody := raw
	if targetFormat == providers.FormatClaude {
		targetBody = executor.EnsureClaudeMessagesFor(raw, provider, modelStr)
	}
	// Gemini-native targets keep the OpenAI shape here: the project's real
	// Gemini executor (ForwardOpenAI with cfg.Format == "gemini-native")
	// performs its own OpenAI→Gemini conversion as part of dispatch, so
	// doubling it here would show the workbench a body that dispatch never
	// actually sends. Reporting the pre-dispatch OpenAI body plus the target
	// URL is the honest "what would be sent next" answer at this step.

	var decoded map[string]any
	if uerr := json.Unmarshal(targetBody, &decoded); uerr != nil {
		// Claude Messages bodies always decode to an object; keep the raw
		// string as a fallback only in case of an unexpected shape.
		decoded = map[string]any{"_raw": string(targetBody)}
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"result": map[string]any{
			"url":     cfg.BaseURL,
			"headers": map[string]string{cfg.AuthHeader: cfg.AuthScheme},
			"body":    decoded,
		},
	})
}

// detectBodyFormat mirrors upstream services/provider.js detectFormat enough
// for the workbench's three steps: Gemini (native "contents" array), Claude
// (system/anthropic_version, or Claude-shaped content blocks), else OpenAI.
func detectBodyFormat(body map[string]any) string {
	if _, ok := body["contents"].([]any); ok {
		return providers.FormatGemini
	}
	if translator.IsClaudeMessageBody(mustMarshal(body)) {
		return providers.FormatClaude
	}
	if _, ok := body["system"]; ok {
		return providers.FormatClaude
	}
	if _, ok := body["anthropic_version"]; ok {
		return providers.FormatClaude
	}
	return providers.FormatOpenAI
}

func mustMarshal(v any) []byte {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return raw
}

// targetFormatForProvider mirrors upstream getTargetFormat: a provider whose
// registry entry (or custom-node wire) declares a non-OpenAI Format speaks
// that; everything else is OpenAI Chat Completions.
func targetFormatForProvider(provider string) string {
	if cfg, ok := providers.KnownProviders[provider]; ok && cfg.Format == providers.FormatClaude {
		return providers.FormatClaude
	}
	if wire, ok := providers.CompatibleNodeWires[provider]; ok && wire.Format != "" {
		return wire.Format
	}
	return providers.FormatOpenAI
}

// translatorSendRequest mirrors upstream's {provider, model, body, confirm}.
// confirm is this port's addition: send dials a real provider and spends a
// real account's quota, so the workbench must ask for it explicitly rather
// than firing on every click of a shared debug button.
type translatorSendRequest struct {
	Provider string         `json:"provider"`
	Model    string         `json:"model"`
	Body     map[string]any `json:"body"`
	Confirm  bool           `json:"confirm"`
}

// HandleTranslatorSend handles POST /api/translator/send.
//
// WARNING: this endpoint dials the configured upstream provider for real,
// using a real connection's credentials, and spends that account's quota.
// It is gated on an explicit {"confirm": true} in the request body on top of
// the dashboard-session auth every workbench route already requires, so a
// stray or scripted POST (or a client that forgot to set the flag) cannot
// silently burn quota.
func (h *MediaHandler) HandleTranslatorSend(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err != nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "failed to read body"})
		return
	}
	defer func() { _ = r.Body.Close() }()

	var req translatorSendRequest
	if err := json.Unmarshal(body, &req); err != nil || req.Provider == "" || req.Model == "" || req.Body == nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "provider, model, and body required"})
		return
	}
	if !req.Confirm {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error":   "confirm:true required — this sends a real request to the configured provider and spends that account's quota",
		})
		return
	}
	if h.ChatH == nil {
		handlerutil.WriteJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": "chat handler unavailable"})
		return
	}

	ctx := r.Context()
	conn, connData, err := h.ChatH.GetBestConnectionWithContext(ctx, req.Provider, "", nil, req.Model)
	if err != nil || conn == nil || connData == nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": mediaConnectionError(err, req.Provider)})
		return
	}
	cfg, err := h.ChatH.GetProviderConfig(req.Provider, connData)
	if err != nil || cfg == nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": fmt.Sprintf("no provider config for %s: %v", req.Provider, err)})
		return
	}
	apiKey := chat.ExtractAPIKey(connData)
	if apiKey == "" && !providers.IsLocalByDesign(req.Provider) {
		handlerutil.WriteJSON(w, http.StatusUnauthorized, map[string]any{"success": false, "error": "no API key found"})
		return
	}
	client, err := h.ChatH.GetClientForConnection(connData)
	if err != nil {
		handlerutil.WriteJSON(w, http.StatusBadGateway, map[string]any{"success": false, "error": err.Error()})
		return
	}

	raw, err := json.Marshal(req.Body)
	if err != nil {
		handlerutil.WriteJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": err.Error()})
		return
	}
	isStream, _ := req.Body["stream"].(bool)
	if _, hasStream := req.Body["stream"]; !hasStream {
		isStream = true
	}

	execFn := executor.Get(req.Provider)
	if execFn == nil {
		execFn = executor.Default()
	}
	execReq := &executor.Request{
		Ctx:      ctx,
		Client:   client,
		Config:   cfg,
		Provider: req.Provider,
		APIKey:   apiKey,
		Body:     raw,
		IsStream: isStream,
	}

	// The real executor writes headers and body straight to w, same as the
	// production chat path — the provider's raw reply (SSE or JSON) is what
	// the workbench saves to 5_res_provider.txt.
	var buf bytes.Buffer
	execReq.ResponseBuf = &buf
	if execErr := execFn(w, execReq); execErr != nil {
		handlerutil.WriteJSON(w, http.StatusBadGateway, map[string]any{"success": false, "error": execErr.Error()})
		return
	}
}
