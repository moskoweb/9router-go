package chat

import (
	"context"
	json "encoding/json/v2"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"9router/proxy/internal/models"
)

// expiryFirstMinHours floors the hours a deadline may contribute, so a reset
// seconds away cannot divide the score by ~0. OmniRoute@v3.8.54
// EXPIRY_FIRST_DEFAULTS.minHours.
const expiryFirstMinHours = 0.25

// expiryFirstExhaustedFraction is the floor under which an account counts as
// spent and is never preferred (OmniRoute@v3.8.54 exhaustedFloorPercent: 1).
const expiryFirstExhaustedFraction = 0.01

// ScoreExpiryFirstQuotas scores how much quota an account must burn PER HOUR to
// keep it from being thrown away at its deadline. Higher = more urgent.
//
// Port of OmniRoute@v3.8.54 scoreExpiryFirstQuota
// (open-sse/services/combo/quotaScoring.ts), legacy branch: the gateway stores
// no burn telemetry, so the score is `usable / hoursUntilDeadline`.
//
// `usable` is the tightest remaining fraction across the finite windows, because
// nested windows (a 5h session inside a weekly cap) all decrement together and
// an account can never spend more than its most constrained window allows. Any
// exhausted finite window scores 0: the account has nothing left to burn.
//
// The deadline is the nearest reset of a window longer than the session, when
// one reports a reset. A session refills many times before a weekly cap resets,
// so what is lost is what the longer window still holds at that reset; taking
// the session reset made two subscription accounts trade places every few hours
// (#18541). The session reset is the deadline only when it is the only window,
// or when no longer window reports one. With no reset anywhere the score is the
// bare leftover. No usable window at all returns nil, which ranks neutral.
func ScoreExpiryFirstQuotas(quotas []QuotaWindow, now time.Time) *float64 {
	var usable = 1.0
	var longest, sessionReset *time.Time
	valid := 0

	for _, q := range quotas {
		if q.Unlimited {
			continue
		}
		remaining, ok := QuotaWindowFraction(q)
		if !ok {
			continue
		}
		valid++
		if remaining <= expiryFirstExhaustedFraction {
			zero := 0.0
			return &zero
		}
		usable = math.Min(usable, remaining)

		reset := futureReset(q.ResetAt, now)
		if reset == nil {
			continue
		}
		if IsSessionQuotaWindow(q.Name) {
			sessionReset = earlierTime(sessionReset, reset)
			continue
		}
		longest = earlierTime(longest, reset)
	}

	if valid == 0 {
		return nil
	}

	deadline := longest
	if deadline == nil {
		deadline = sessionReset
	}
	if deadline == nil {
		score := usable
		return &score
	}

	hours := math.Max(expiryFirstMinHours, deadline.Sub(now).Hours())
	score := usable / hours
	return &score
}

// QuotaWindowFraction is the window's remaining fraction in [0,1]: the
// reported percentage, or (total-used)/total when only the counts are known.
// Exported for the same reason as IsSessionQuotaWindow: the dashboard's
// connection-list sort needs the identical fraction this scorer uses.
func QuotaWindowFraction(q QuotaWindow) (float64, bool) {
	if q.RemainingPercentage != nil {
		rem := *q.RemainingPercentage
		if math.IsNaN(rem) || math.IsInf(rem, 0) {
			return 0, false
		}
		return math.Max(0, math.Min(1, rem/100)), true
	}
	if q.Used != nil && q.Total != nil && *q.Total > 0 {
		return math.Max(0, math.Min(1, (*q.Total-*q.Used) / *q.Total)), true
	}
	return 0, false
}

// IsSessionQuotaWindow reports whether a window is the short-lived session cap
// rather than one of the longer windows whose reset is where quota is lost.
// Exported so the dashboard's connection-list sort (usage_providers.go) can
// pick out the same "5h" window group this scorer uses, instead of
// re-deriving its own pattern.
func IsSessionQuotaWindow(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "session") ||
		strings.Contains(lower, "5h") ||
		strings.Contains(lower, "5-hour")
}

// IsWeeklyQuotaWindow reports whether a window's name looks like the 7-day
// quota cap, the mirror of IsSessionQuotaWindow for the window this file's
// resetWeekday fallback applies to.
func IsWeeklyQuotaWindow(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "weekly") ||
		strings.Contains(lower, "7d") ||
		strings.Contains(lower, "seven_day") ||
		strings.Contains(lower, "7-day")
}

// EstimateWeeklyReset estimates when a weekly (7-day) quota window next
// resets, given only the day of the week it resets on. It is the fallback
// ScoreExpiryFirstQuotas uses when a connection's weekly window carries no
// ResetAt because the provider's API did not report one (or reported it
// late): some deadline estimate is better than none for expiry-first
// prioritization, so this does not need minute-level precision. The scheduler
// package reuses this same function (internal/schedule) so the ping-priority
// ordering and the chat-routing priority never estimate two different
// deadlines for the same declared weekday.
//
// The returned instant is always noon UTC (12:00:00) of the matching day,
// not midnight: the real reset hour is unknown (only the day is declared),
// and anchoring on midnight would make "today" almost never actionable,
// since by the time `now` is observed it is already past the start of its
// own day. Noon instead gives a genuine two-way split within the matching
// day — before noon still counts as this week's occurrence, at/after noon
// rolls to next week — without claiming any precision the input does not
// have.
//
// weekday follows time.Weekday (0=Sunday..6=Saturday); an out-of-range value
// is wrapped into it rather than rejected, since every caller already
// validates the stored value before it reaches here.
func EstimateWeeklyReset(weekday int, now time.Time) time.Time {
	now = now.UTC()
	target := time.Weekday(((weekday % 7) + 7) % 7)
	anchor := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	delta := (int(target) - int(anchor.Weekday()) + 7) % 7
	candidate := anchor.AddDate(0, 0, delta)
	if !candidate.After(now) {
		candidate = candidate.AddDate(0, 0, 7)
	}
	return candidate
}

// futureReset returns reset when it parses to a usable instant, nil otherwise.
// A reset in the past has already refilled its window and caps nothing, so the
// caller falls through to the leftover-only score.
func futureReset(reset *time.Time, now time.Time) *time.Time {
	if reset == nil || reset.IsZero() || !reset.After(now) {
		return nil
	}
	return reset
}

func earlierTime(current, candidate *time.Time) *time.Time {
	if current == nil || candidate.Before(*current) {
		return candidate
	}
	return current
}

// OrderByExpiryFirstScores ranks models by their expiry-first scores, with the
// same rank mapping as OrderByTokenmaxxingScores: positive score -> 1.0+score,
// nil (no quota data) -> 0.5, zero (exhausted) -> 0.0. Stable, descending.
func OrderByExpiryFirstScores(modelsList []string, scores map[string]*float64) []string {
	if len(modelsList) <= 1 {
		return modelsList
	}

	order := make([]string, len(modelsList))
	copy(order, modelsList)

	rank := func(m string) float64 {
		sc := scores[m]
		if sc == nil {
			return 0.5
		}
		if *sc <= 0 {
			return 0.0
		}
		return 1.0 + *sc
	}

	sort.SliceStable(order, func(i, j int) bool {
		return rank(order[i]) > rank(order[j])
	})

	return order
}

type expiryFirstCacheEntry struct {
	score     *float64
	fetchedAt time.Time
}

var (
	expiryFirstCacheMu      sync.RWMutex
	expiryFirstCache        = make(map[string]expiryFirstCacheEntry)
	expiryFirstTTL          = 60 * time.Second
	maxExpiryFirstCacheSize = 500
)

// ClearExpiryFirstCache resets the in-memory cache (for testing).
func ClearExpiryFirstCache() {
	expiryFirstCacheMu.Lock()
	defer expiryFirstCacheMu.Unlock()
	expiryFirstCache = make(map[string]expiryFirstCacheEntry)
}

// applyExpiryFirstRouting orders a combo's models so the account whose quota
// expires soonest is tried first. Same per-provider grouping and cache shape as
// applyTokenmaxxingRouting: one connection read per provider, not per model.
func (h *ChatHandler) applyExpiryFirstRouting(ctx context.Context, modelsList []string) []string {
	if len(modelsList) <= 1 {
		return modelsList
	}

	scores := make(map[string]*float64)
	now := time.Now()

	providerModels := make(map[string][]string)
	for _, m := range modelsList {
		prefix, _, ok := strings.Cut(m, "/")
		if !ok {
			scores[m] = nil
			continue
		}
		canonical := resolveProviderAlias(prefix)
		providerModels[canonical] = append(providerModels[canonical], m)
	}

	var allTableConns []*models.ProviderConnection
	var allTableConnsFetched bool

	for canonical, groupModels := range providerModels {
		allCached := true
		for _, m := range groupModels {
			expiryFirstCacheMu.RLock()
			entry, ok := expiryFirstCache[m]
			expiryFirstCacheMu.RUnlock()
			if !ok || time.Since(entry.fetchedAt) >= expiryFirstTTL {
				allCached = false
				break
			}
		}
		if allCached && len(groupModels) > 0 {
			for _, m := range groupModels {
				expiryFirstCacheMu.RLock()
				scores[m] = expiryFirstCache[m].score
				expiryFirstCacheMu.RUnlock()
			}
			continue
		}

		score := h.resolveProviderExpiryFirstScore(ctx, canonical, now, &allTableConns, &allTableConnsFetched)

		expiryFirstCacheMu.Lock()
		for _, m := range groupModels {
			if len(expiryFirstCache) >= maxExpiryFirstCacheSize {
				for k := range expiryFirstCache {
					delete(expiryFirstCache, k)
					break
				}
			}
			expiryFirstCache[m] = expiryFirstCacheEntry{score: score, fetchedAt: now}
			scores[m] = score
		}
		expiryFirstCacheMu.Unlock()
	}

	return OrderByExpiryFirstScores(modelsList, scores)
}

// resolveProviderTokenmaxxingQuotas collects the quota windows one provider's
// connections report, shared by the tokenmaxxing and expiry-first scorers so the
// two strategies cannot drift apart on how a window is read.
func (h *ChatHandler) resolveProviderTokenmaxxingQuotas(ctx context.Context, canonicalProvider string, now time.Time, allTableConns *[]*models.ProviderConnection, allTableConnsFetched *bool) [][]QuotaWindow {
	if h.Repo == nil {
		return nil
	}
	conns, err := h.eligibleConnectionsForRequest(ctx, canonicalProvider, true)
	if err != nil || len(conns) == 0 {
		if !*allTableConnsFetched {
			*allTableConnsFetched = true
			if conns2, err2 := h.eligibleConnectionsForRequest(ctx, "", true); err2 == nil {
				*allTableConns = conns2
			}
		}
		var filtered []*models.ProviderConnection
		for _, c := range *allTableConns {
			if c != nil && (strings.EqualFold(c.Provider, canonicalProvider) || strings.EqualFold(resolveProviderAlias(c.Provider), canonicalProvider)) {
				filtered = append(filtered, c)
			}
		}
		conns = filtered
		if len(conns) == 0 {
			return nil
		}
	}

	perConn := make([][]QuotaWindow, 0, len(conns))
	for _, c := range conns {
		if c == nil {
			continue
		}

		var quotas []QuotaWindow

		// Check agQuotaCache for antigravity connections (RefreshAntigravityQuota already folds weekly buckets here)
		if strings.EqualFold(canonicalProvider, "antigravity") {
			agQuotaMu.RLock()
			if modelQuotas, ok := agQuotaCache[c.ID]; ok {
				for modelName, mq := range modelQuotas {
					rp := mq.RemainingPercentage
					reset := mq.ResetAt
					quotas = append(quotas, QuotaWindow{
						Name:                modelName,
						RemainingPercentage: &rp,
						ResetAt:             &reset,
					})
				}
			}
			agQuotaMu.RUnlock()
		}

		quotas = append(quotas, ParseConnectionQuotaWindows(c, now)...)
		perConn = append(perConn, quotas)
	}

	return perConn
}

// ParseConnectionQuotaWindows reads one connection's `data.quotas` JSON blob
// (and its `rateLimitedUntil` field) into QuotaWindows, applying the
// resetWeekday fallback the same way resolveProviderTokenmaxxingQuotas does.
//
// Exported and connection-scoped (no provider/repo lookup) so a caller that
// already holds the connection row — the dashboard's connection-list sort in
// particular — reads the identical quota data the chat-routing scorers use,
// without going through a ChatHandler.
func ParseConnectionQuotaWindows(c *models.ProviderConnection, now time.Time) []QuotaWindow {
	if c == nil || c.Data == "" {
		return nil
	}
	var data map[string]any
	if json.Unmarshal([]byte(c.Data), &data) != nil {
		return nil
	}

	var quotas []QuotaWindow
	if qMap, ok := data["quotas"].(map[string]any); ok {
		for name, qVal := range qMap {
			qw := QuotaWindow{Name: name}
			if qObj, ok := qVal.(map[string]any); ok {
				if rp, ok := qObj["remainingPercentage"].(float64); ok {
					qw.RemainingPercentage = &rp
				} else if rpInt, ok := qObj["remainingPercentage"].(int); ok {
					f := float64(rpInt)
					qw.RemainingPercentage = &f
				}
				if used, ok := qObj["used"].(float64); ok {
					qw.Used = &used
				} else if usedInt, ok := qObj["used"].(int); ok {
					f := float64(usedInt)
					qw.Used = &f
				}
				if total, ok := qObj["total"].(float64); ok {
					qw.Total = &total
				} else if totalInt, ok := qObj["total"].(int); ok {
					f := float64(totalInt)
					qw.Total = &f
				}
				if unlim, ok := qObj["unlimited"].(bool); ok {
					qw.Unlimited = unlim
				} else if unlimStr, ok := qObj["isUnlimited"].(bool); ok {
					qw.Unlimited = unlimStr
				}
				if resetStr, ok := qObj["resetAt"].(string); ok && resetStr != "" {
					if t, err := time.Parse(time.RFC3339, resetStr); err == nil {
						qw.ResetAt = &t
					}
				}
			}
			quotas = append(quotas, qw)
		}
	}

	// Fallback deadline: a weekly window the API reported with no resetAt
	// still needs *some* deadline for expiry-first scoring to prioritize it
	// correctly. A real ResetAt from the API is never overwritten — this only
	// fills a gap, never replaces data.
	if c.ResetWeekday != nil {
		for i := range quotas {
			if quotas[i].ResetAt == nil && IsWeeklyQuotaWindow(quotas[i].Name) {
				estimate := EstimateWeeklyReset(*c.ResetWeekday, now)
				quotas[i].ResetAt = &estimate
			}
		}
	}

	if rateLimitedUntil, ok := data["rateLimitedUntil"].(string); ok && rateLimitedUntil != "" {
		if t, err := time.Parse(time.RFC3339, rateLimitedUntil); err == nil && t.After(now) {
			zeroVal := 0.0
			quotas = append(quotas, QuotaWindow{
				Name:                "rateLimited",
				RemainingPercentage: &zeroVal,
				ResetAt:             &t,
			})
		}
	}

	return quotas
}

func (h *ChatHandler) resolveProviderExpiryFirstScore(ctx context.Context, canonicalProvider string, now time.Time, allTableConns *[]*models.ProviderConnection, allTableConnsFetched *bool) *float64 {
	var best *float64
	for _, quotas := range h.resolveProviderTokenmaxxingQuotas(ctx, canonicalProvider, now, allTableConns, allTableConnsFetched) {
		sc := ScoreExpiryFirstQuotas(quotas, now)
		if sc != nil && (best == nil || *sc > *best) {
			best = sc
		}
	}
	return best
}
