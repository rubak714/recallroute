package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/rubak714/recallroute/backend/internal/router"
)

func (s *Store) LogAttempts(ctx context.Context, user int64, requestID, task string, need int, attempts []router.Attempt) error {
	batch := &pgx.Batch{}
	for i, a := range attempts {
		batch.Queue(`insert into attempts
			(user_id, request_id, position, task, need, model, tier, outcome, reason, latency_ms, in_tokens, out_tokens, cost_usd)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
			user, requestID, i+1, task, need, a.Model, a.Tier, a.Outcome, a.Reason, a.LatencyMS, a.InTokens, a.OutTokens, a.CostUSD)
	}
	return s.db.SendBatch(ctx, batch).Close()
}

type ModelStats struct {
	Model    string  `json:"model"`
	Calls    int     `json:"calls"`
	OK       int     `json:"ok"`
	Rejected int     `json:"rejected"`
	Errors   int     `json:"errors"`
	MedianMS float64 `json:"median_ms"`
	P95MS    float64 `json:"p95_ms"`
	CostUSD  float64 `json:"cost_usd"`
}

func (s *Store) ModelStats(ctx context.Context, user int64) ([]ModelStats, error) {
	rows, _ := s.db.Query(ctx, `
		select model, count(*),
		       count(*) filter (where outcome = 'ok'),
		       count(*) filter (where outcome = 'rejected'),
		       count(*) filter (where outcome = 'error'),
		       percentile_cont(0.5) within group (order by latency_ms),
		       percentile_cont(0.95) within group (order by latency_ms),
		       sum(cost_usd)
		from attempts where user_id = $1
		group by model order by count(*) desc, model`, user)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[ModelStats])
}

type Route struct {
	Task     string           `json:"task"`
	Need     int              `json:"need"`
	Attempts []router.Attempt `json:"attempts"`
}

// RecentRoutes returns the last 20 requests, newest first, with their attempts
// in the order they happened.
func (s *Store) RecentRoutes(ctx context.Context, user int64) ([]Route, error) {
	rows, _ := s.db.Query(ctx, `
		select task, need, json_agg(json_build_object(
		           'model', model, 'tier', tier, 'outcome', outcome, 'reason', reason, 'latency_ms', latency_ms,
		           'in_tokens', in_tokens, 'out_tokens', out_tokens, 'cost_usd', cost_usd) order by position)
		from attempts where user_id = $1
		group by request_id, task, need order by max(id) desc limit 20`, user)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Route])
}
