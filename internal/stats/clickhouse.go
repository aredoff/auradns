package stats

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/auradns/auradns/pkg/clickhouse"
)

type ClickHouseRepository struct {
	client *clickhouse.Client
}

func OpenClickHouse(ctx context.Context, cfg clickhouse.Config) (*ClickHouseRepository, error) {
	client, err := clickhouse.Open(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := client.Migrate(ctx); err != nil {
		_ = client.Close()
		return nil, err
	}
	return &ClickHouseRepository{client: client}, nil
}

func (r *ClickHouseRepository) Close() error {
	return r.client.Close()
}

func (r *ClickHouseRepository) GetSummary(window TimeWindow) (*StatsSummary, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var blocked, allowed, total uint64
	err := r.client.Conn().QueryRow(ctx, `
SELECT
    countIf(action = 'blocked'),
    countIf(action = 'allowed'),
    count()
FROM query_stats
WHERE created_at >= ? AND created_at < ?`, window.Since, window.Until).Scan(&blocked, &allowed, &total)
	if err != nil {
		return nil, err
	}
	return &StatsSummary{
		Blocked: int64(blocked),
		Allowed: int64(allowed),
		Total:   int64(total),
	}, nil
}

func (r *ClickHouseRepository) GetTopDomains(window TimeWindow, limit int, action string) ([]TopDomain, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	query := `
SELECT domain, count() AS cnt, action
FROM query_stats
WHERE created_at >= ? AND created_at < ?`
	args := []any{window.Since, window.Until}
	if action != "" {
		query += ` AND action = ?`
		args = append(args, action)
	}
	query += ` GROUP BY domain, action ORDER BY cnt DESC LIMIT ?`
	args = append(args, limit)

	rows, err := r.client.Conn().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []TopDomain
	for rows.Next() {
		var d TopDomain
		var count uint64
		if err := rows.Scan(&d.Domain, &count, &d.Action); err != nil {
			return nil, err
		}
		d.Count = int64(count)
		result = append(result, d)
	}
	return result, rows.Err()
}

func recentWhere(filter RecentFilter) (string, []any) {
	query := `WHERE created_at >= ? AND created_at < ?`
	args := []any{filter.Since, filter.Until}
	if filter.Action != "" {
		query += ` AND action = ?`
		args = append(args, filter.Action)
	}
	if filter.Domain != "" {
		query += ` AND domain LIKE ?`
		args = append(args, "%"+filter.Domain+"%")
	}
	if filter.ClientIP != "" {
		query += ` AND client_ip LIKE ?`
		pattern := filter.ClientIP
		if !strings.Contains(pattern, "%") {
			pattern += "%"
		}
		args = append(args, pattern)
	}
	return query, args
}

func (r *ClickHouseRepository) GetRecentQueries(filter RecentFilter) (*RecentPage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	where, args := recentWhere(filter)

	var total uint64
	if err := r.client.Conn().QueryRow(ctx, `SELECT count() FROM query_stats `+where, args...).Scan(&total); err != nil {
		return nil, err
	}

	query := `
SELECT
    toInt64(cityHash64(domain, client_ip, action, created_at)) AS id,
    domain,
    client_ip,
    action,
    created_at
FROM query_stats ` + where + `
ORDER BY created_at DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), filter.Limit, filter.Offset)

	rows, err := r.client.Conn().Query(ctx, query, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []QueryStat
	for rows.Next() {
		var q QueryStat
		if err := rows.Scan(&q.ID, &q.Domain, &q.ClientIP, &q.Action, &q.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan recent query: %w", err)
		}
		q.CreatedAt = q.CreatedAt.UTC()
		items = append(items, q)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if items == nil {
		items = []QueryStat{}
	}

	page := 1
	if filter.Limit > 0 {
		page = filter.Offset/filter.Limit + 1
	}

	return &RecentPage{
		Items: items,
		Total: int64(total),
		Page:  page,
		Limit: filter.Limit,
	}, nil
}

func (r *ClickHouseRepository) GetTimeSeries(window TimeWindow) (*TimeSeriesStats, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	interval := chooseInterval(window.Since, window.Until)
	selectExpr, groupExpr := intervalBucket(interval)
	query := fmt.Sprintf(`
SELECT
    %s,
    countIf(action = 'blocked') AS blocked,
    countIf(action = 'allowed') AS allowed,
    count() AS total
FROM query_stats
WHERE created_at >= ? AND created_at < ?
GROUP BY %s
ORDER BY bucket`, selectExpr, groupExpr)

	rows, err := r.client.Conn().Query(ctx, query, window.Since, window.Until)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var points []TimeSeriesPoint
	for rows.Next() {
		var p TimeSeriesPoint
		var blocked, allowed, total uint64
		if err := rows.Scan(&p.Time, &blocked, &allowed, &total); err != nil {
			return nil, err
		}
		p.Blocked = int64(blocked)
		p.Allowed = int64(allowed)
		p.Total = int64(total)
		points = append(points, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if points == nil {
		points = []TimeSeriesPoint{}
	}
	points = fillTimeSeries(window, interval, points)
	return &TimeSeriesStats{Interval: interval, Points: points}, nil
}
