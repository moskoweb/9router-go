// Port of the Translator Workbench debug tool's HTTP contract. See
// internal/handlers/media/translator_workbench.go for the server side — this
// file only mirrors its request/response shapes, never reimplements any
// translation logic.
import { getAuthHeaders, request } from '../runtime'

/** The closed allowlist of file names the backend ever reads or writes. */
export const TRANSLATOR_WORKBENCH_FILES = [
  '1_req_client.json',
  '2_req_source.json',
  '3_req_openai.json',
  '4_req_target.json',
  '5_res_provider.txt',
  '6_res_openai.txt',
  '7_res_client.txt',
  '7_res_client.json',
] as const

export type TranslatorWorkbenchFile = (typeof TRANSLATOR_WORKBENCH_FILES)[number]

export interface TranslatorDetectResult {
  provider: string
  model: string
  sourceFormat: string
  targetFormat: string
}

export interface TranslatorBodyResult {
  body: Record<string, unknown>
}

export interface TranslatorTargetResult {
  url: string
  headers: Record<string, string>
  body: Record<string, unknown>
}

const translatorEndpoints = {
  /**
   * Loads one workbench file's saved content. A file never saved answers 404
   * — callers should treat that as an empty editor, not an error.
   */
  loadTranslatorFile: (file: TranslatorWorkbenchFile) =>
    request<{ success: boolean; content: string }>(
      `/api/translator/load?file=${encodeURIComponent(file)}`
    ),

  saveTranslatorFile: (file: TranslatorWorkbenchFile, content: string) =>
    request<{ success: boolean }>('/api/translator/save', {
      method: 'POST',
      body: JSON.stringify({ file, content }),
    }),

  /** Step 1: detect provider/model and source/target wire format. */
  translateDetect: (body: Record<string, unknown>) =>
    request<{ success: boolean; result: TranslatorDetectResult }>('/api/translator/translate', {
      method: 'POST',
      body: JSON.stringify({ step: 1, body }),
    }),

  /** Step 2: client/source body -> OpenAI Chat Completions intermediate shape. */
  translateToOpenAI: (body: Record<string, unknown>) =>
    request<{ success: boolean; result: TranslatorBodyResult }>('/api/translator/translate', {
      method: 'POST',
      body: JSON.stringify({ step: 2, body }),
    }),

  /**
   * Step 3: OpenAI intermediate (carrying `provider` + `model`) -> the
   * resolved provider's target wire format, plus the URL/headers dispatch
   * would use.
   */
  translateToTarget: (body: Record<string, unknown>) =>
    request<{ success: boolean; result: TranslatorTargetResult }>('/api/translator/translate', {
      method: 'POST',
      body: JSON.stringify({ step: 3, body }),
    }),

  /**
   * Dispatches a REAL request to the configured provider connection and
   * spends that account's quota. `confirm: true` is mandatory on top of the
   * dashboard-session auth gate — never call this without an explicit,
   * just-clicked operator confirmation. The reply may be a raw SSE stream or
   * a plain JSON error, so this returns the raw Response for the caller to
   * read as text.
   */
  sendTranslatorWorkbench: (payload: {
    provider: string
    model: string
    body: Record<string, unknown>
    confirm: true
  }): Promise<Response> =>
    fetch('/api/translator/send', {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(payload),
    }),
}

export default translatorEndpoints
