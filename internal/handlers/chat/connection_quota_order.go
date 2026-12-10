package chat

import (
	"sort"
	"strings"
	"time"

	"9router/proxy/internal/models"
)

// quotaSortCriterion selects the session or weekly quota window.
type quotaSortCriterion int

const (
	quotaSortNone quotaSortCriterion = iota
	quotaSortFiveHour
	quotaSortSevenDay
)

// parseQuotaSortMode reads the "sevenDay:asc|desc" / "fiveHour:asc|desc" shape
// of the sort query param. ok is false for every other sortMode value (the
// other connection strategies).
func parseQuotaSortMode(sortMode string) (criterion quotaSortCriterion, ascending bool, ok bool) {
	axis, dir, hasColon := strings.Cut(sortMode, ":")
	if !hasColon {
		return quotaSortNone, false, false
	}
	switch axis {
	case "fiveHour":
		criterion = quotaSortFiveHour
	case "sevenDay":
		criterion = quotaSortSevenDay
	default:
		return quotaSortNone, false, false
	}
	switch dir {
	case "asc":
		return criterion, true, true
	case "desc":
		return criterion, false, true
	default:
		return quotaSortNone, false, false
	}
}

// connectionQuotaFraction uses the tightest remaining fraction among matching
// windows. A connection with no usable reading sorts after ranked connections.
func connectionQuotaFraction(c *models.ProviderConnection, criterion quotaSortCriterion, now time.Time) (fraction float64, ok bool) {
	if window := cachedConnectionQuotaWindow(c, criterion, now); window.hasFraction {
		return window.fraction, true
	}
	matches := IsSessionQuotaWindow
	if criterion == quotaSortSevenDay {
		matches = IsWeeklyQuotaWindow
	}
	found := false
	best := 1.0
	for _, qw := range ParseConnectionQuotaWindows(c, now) {
		if qw.Unlimited || !matches(qw.Name) {
			continue
		}
		frac, fracOK := QuotaWindowFraction(qw)
		if !fracOK {
			continue
		}
		found = true
		if frac < best {
			best = frac
		}
	}
	return best, found
}

// sortProviderConnectionsByQuota orders connections by remaining fraction of
// one quota window (ascending = closest to exhausted first, descending =
// most headroom first). Connections with no window of that kind always sort
// last, independent of direction: there is nothing to rank them by, and
// putting them first on the descending pass would read as "these have the
// most quota left" when the true answer is "unknown".
func sortProviderConnectionsByQuota(conns []*models.ProviderConnection, criterion quotaSortCriterion, ascending bool, now time.Time) {
	type scored struct {
		conn     *models.ProviderConnection
		fraction float64
		hasData  bool
	}
	scoredConns := make([]scored, len(conns))
	for i, c := range conns {
		frac, ok := connectionQuotaFraction(c, criterion, now)
		scoredConns[i] = scored{conn: c, fraction: frac, hasData: ok}
	}
	sort.SliceStable(scoredConns, func(i, j int) bool {
		a, b := scoredConns[i], scoredConns[j]
		if a.hasData != b.hasData {
			return a.hasData
		}
		if !a.hasData {
			return false // stable: keep original relative order among the unranked
		}
		if ascending {
			return a.fraction < b.fraction
		}
		return a.fraction > b.fraction
	})
	for i, s := range scoredConns {
		conns[i] = s.conn
	}
}

func parseQuotaResetSortMode(mode string) (criterion quotaSortCriterion, ascending bool) {
	switch mode {
	case "fiveHour:reset":
		return quotaSortFiveHour, true
	case "fiveHour:reset-desc":
		return quotaSortFiveHour, false
	case "sevenDay:reset":
		return quotaSortSevenDay, true
	case "sevenDay:reset-desc":
		return quotaSortSevenDay, false
	default:
		return quotaSortNone, false
	}
}

// SortConnectionsByQuota applies a quota strategy in place, preserving the
// original order on ties. It reports false for other routing strategies.
func SortConnectionsByQuota(conns []*models.ProviderConnection, mode string, now time.Time) bool {
	if criterion, ascending := parseQuotaResetSortMode(mode); criterion != quotaSortNone {
		if len(conns) > 1 {
			sortConnectionsByQuotaReset(conns, criterion, ascending, now)
		}
		return true
	}
	criterion, ascending, ok := parseQuotaSortMode(mode)
	if ok && len(conns) > 1 {
		sortProviderConnectionsByQuota(conns, criterion, ascending, now)
	}
	return ok
}

// IsQuotaSortMode reports whether a strategy ranks accounts by quota balance or reset time.
func IsQuotaSortMode(mode string) bool {
	criterion, _ := parseQuotaResetSortMode(mode)
	_, _, balance := parseQuotaSortMode(mode)
	return criterion != quotaSortNone || balance
}
