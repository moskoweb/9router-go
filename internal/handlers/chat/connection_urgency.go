package chat

import (
	"sort"
	"time"

	"9router/proxy/internal/models"
)

// orderConnectionsByQuotaUrgency ranks conns "burn the most urgent quota
// first": the connection whose chosen window kind (the weekly 7-day cap for
// "expiry-urgency", the 5-hour session cap for "session-urgency") is closest
// to being thrown away at its reset sorts first. This is the real-dispatch
// counterpart of applyExpiryFirstRouting (expiry_first.go): that function
// ranks a combo's MODEL NAMES before a fallback chain is tried; this one
// ranks real CONNECTIONS of the same provider before one of them is picked
// to serve an ordinary (non-combo) request. Both reuse the identical scoring
// primitives (ScoreExpiryFirstQuotas, ParseConnectionQuotaWindows,
// QuotaWindowFraction) so the two paths can never disagree about which
// account is more urgent — there is exactly one urgency formula in this
// codebase, applied at two call sites.
//
// The window list is filtered to `matches` before scoring: ScoreExpiryFirstQuotas
// picks the tightest-fraction window and the longest non-session deadline out
// of whatever it is given, which is correct when comparing different models
// across different providers (applyExpiryFirstRouting's use case) but wrong
// here — a 7-day-urgency rotation must not be swayed by an account's 5-hour
// standing and vice versa, since the two strategies are deliberately scoped to
// one window kind each.
//
// Rank mapping mirrors OrderByExpiryFirstScores exactly (nil -> 0.5 neutral,
// exhausted -> 0.0, live score -> 1.0+score, descending, stable): a connection
// with no readable window of this kind is never preferred over one the
// gateway knows is still usable (a live score is always > 0.5+anything, since
// expiryFirstMinHours floors the deadline so the score cannot vanish), but it
// still outranks a connection the gateway knows is already spent (0.0). That
// is the same "never jump the queue on missing data, never win over good
// data" rule the task asked this file to inherit.
func orderConnectionsByQuotaUrgency(conns []*models.ProviderConnection, now time.Time, matches func(string) bool) []*models.ProviderConnection {
	if len(conns) <= 1 {
		return conns
	}

	type scored struct {
		conn *models.ProviderConnection
		rank float64
	}
	scoredConns := make([]scored, len(conns))
	for i, c := range conns {
		var windows []QuotaWindow
		if c != nil {
			for _, qw := range ParseConnectionQuotaWindows(c, now) {
				if matches(qw.Name) {
					windows = append(windows, qw)
				}
			}
		}
		scoredConns[i] = scored{conn: c, rank: expiryUrgencyRank(ScoreExpiryFirstQuotas(windows, now))}
	}

	sort.SliceStable(scoredConns, func(i, j int) bool {
		return scoredConns[i].rank > scoredConns[j].rank
	})

	ordered := make([]*models.ProviderConnection, len(conns))
	for i, s := range scoredConns {
		ordered[i] = s.conn
	}
	return ordered
}

// expiryUrgencyRank is OrderByExpiryFirstScores's rank mapping, reused
// verbatim for connections instead of model names: nil (no usable window)
// sits in the neutral middle, an exhausted window (score == 0) always sorts
// last, and any live score always sorts above both.
func expiryUrgencyRank(sc *float64) float64 {
	if sc == nil {
		return 0.5
	}
	if *sc <= 0 {
		return 0.0
	}
	return 1.0 + *sc
}
