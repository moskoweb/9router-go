package chat

import (
	"sort"
	"strings"
	"sync"
	"time"

	"9router/proxy/internal/models"
)

type connectionResetWindow struct {
	resetAt     time.Time
	exhausted   bool
	fraction    float64
	hasFraction bool
}

type connectionQuotaSnapshot struct {
	at              time.Time
	session, weekly connectionResetWindow
}

const maxRoutingQuotaSnapshots = 512

var routingQuotaSnapshots = struct {
	sync.Mutex
	byConnection map[string]connectionQuotaSnapshot
}{byConnection: make(map[string]connectionQuotaSnapshot)}

func (s *connectionQuotaSnapshot) observe(quota QuotaWindow, exhausted bool) {
	var slot *connectionResetWindow
	if IsSessionQuotaWindow(quota.Name) {
		slot = &s.session
	} else if IsWeeklyQuotaWindow(quota.Name) {
		slot = &s.weekly
	} else {
		return
	}
	if quota.Unlimited || quota.ResetAt == nil || !quota.ResetAt.After(s.at) {
		return
	}
	if slot.resetAt.IsZero() || quota.ResetAt.Before(slot.resetAt) {
		slot.resetAt = *quota.ResetAt
	}
	fraction, hasFraction := QuotaWindowFraction(quota)
	slot.exhausted = slot.exhausted || exhausted || (hasFraction && fraction <= 0)
	if hasFraction && (!slot.hasFraction || fraction < slot.fraction) {
		slot.fraction, slot.hasFraction = fraction, true
	}
}

// RememberConnectionQuotaResets shares successful dashboard quota reads with
// routing, retaining only quota window metadata.
func RememberConnectionQuotaResets(connectionID, provider string, quotas map[string]any, now time.Time) {
	snapshot := connectionQuotaSnapshot{at: now}
	for name, value := range quotas {
		// These Codex windows apply to separate features.
		if provider == "codex" && (strings.HasPrefix(name, "review_") || strings.HasPrefix(name, "spark_")) {
			continue
		}
		row, ok := value.(map[string]any)
		if !ok || row["unlimited"] == true || row["isUnlimited"] == true {
			continue
		}
		rawReset, _ := row["resetAt"].(string)
		reset, err := time.Parse(time.RFC3339, rawReset)
		if err != nil {
			continue
		}
		pct, hasPct := row["remainingPercentage"].(float64)
		remaining, hasRemaining := row["remaining"].(float64)
		quota := QuotaWindow{Name: name, ResetAt: &reset}
		if hasPct {
			quota.RemainingPercentage = &pct
		}
		if used, ok := row["used"].(float64); ok {
			quota.Used = &used
		}
		if total, ok := row["total"].(float64); ok {
			quota.Total = &total
		}
		snapshot.observe(quota, hasRemaining && remaining <= 0)
	}
	if snapshot.session.resetAt.IsZero() && snapshot.weekly.resetAt.IsZero() {
		return
	}
	routingQuotaSnapshots.Lock()
	defer routingQuotaSnapshots.Unlock()
	if _, exists := routingQuotaSnapshots.byConnection[connectionID]; !exists && len(routingQuotaSnapshots.byConnection) >= maxRoutingQuotaSnapshots {
		var oldestID string
		oldest := now
		for id, cached := range routingQuotaSnapshots.byConnection {
			if oldestID == "" || cached.at.Before(oldest) {
				oldestID, oldest = id, cached.at
			}
		}
		delete(routingQuotaSnapshots.byConnection, oldestID)
	}
	routingQuotaSnapshots.byConnection[connectionID] = snapshot
}

func (s connectionQuotaSnapshot) window(criterion quotaSortCriterion) connectionResetWindow {
	if criterion == quotaSortSevenDay {
		return s.weekly
	}
	return s.session
}

func cachedConnectionQuotaWindow(c *models.ProviderConnection, criterion quotaSortCriterion, now time.Time) connectionResetWindow {
	if c == nil {
		return connectionResetWindow{}
	}
	routingQuotaSnapshots.Lock()
	cached := routingQuotaSnapshots.byConnection[c.ID]
	routingQuotaSnapshots.Unlock()
	window := cached.window(criterion)

	if c.Provider == "codex" {
		codexQuotaMu.RLock()
		q := codexQuotaCache[c.ID]
		codexReadAt := codexLastRefreshAt[c.ID]
		codexQuotaMu.RUnlock()
		codexWindow, present := q.Session, q.HasSession
		if criterion == quotaSortSevenDay {
			codexWindow, present = q.Weekly, q.HasWeekly
		}
		if present && codexWindow.ResetAt.After(now) &&
			(!window.resetAt.After(now) || codexReadAt.After(cached.at)) {
			fraction, known := QuotaWindowFraction(QuotaWindow{RemainingPercentage: &codexWindow.RemainingPercentage})
			return connectionResetWindow{
				resetAt: codexWindow.ResetAt, exhausted: codexWindow.codexQuotaExhausted(now),
				fraction: fraction, hasFraction: known,
			}
		}
	}
	if window.resetAt.After(now) {
		return window
	}
	return connectionResetWindow{}
}

func connectionNextReset(c *models.ProviderConnection, criterion quotaSortCriterion, now time.Time) connectionResetWindow {
	window := cachedConnectionQuotaWindow(c, criterion, now)
	if !window.resetAt.IsZero() || c == nil {
		return window
	}
	snapshot := connectionQuotaSnapshot{at: now}
	for _, quota := range ParseConnectionQuotaWindows(c, now) {
		snapshot.observe(quota, false)
	}
	window = snapshot.window(criterion)
	if window.resetAt.IsZero() && criterion == quotaSortSevenDay && c.ResetWeekday != nil {
		window.resetAt = EstimateWeeklyReset(*c.ResetWeekday, now)
	}
	return window
}

func sortConnectionsByQuotaReset(conns []*models.ProviderConnection, criterion quotaSortCriterion, ascending bool, now time.Time) {
	type rankedConnection struct {
		conn *models.ProviderConnection
		connectionResetWindow
	}
	ranked := make([]rankedConnection, len(conns))
	for i, conn := range conns {
		ranked[i] = rankedConnection{conn, connectionNextReset(conn, criterion, now)}
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		a, b := ranked[i], ranked[j]
		if a.exhausted != b.exhausted {
			return !a.exhausted
		}
		if a.resetAt.IsZero() {
			return false
		}
		if b.resetAt.IsZero() {
			return true
		}
		if ascending {
			return a.resetAt.Before(b.resetAt)
		}
		return a.resetAt.After(b.resetAt)
	})
	for i, row := range ranked {
		conns[i] = row.conn
	}
}
