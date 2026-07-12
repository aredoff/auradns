package stats

import "time"

type StatsSummary struct {
	Blocked int64 `json:"blocked"`
	Allowed int64 `json:"allowed"`
	Total   int64 `json:"total"`
}

type TopDomain struct {
	Domain string `json:"domain"`
	Count  int64  `json:"count"`
	Action string `json:"action"`
}

type QueryStat struct {
	ID        int64     `json:"id"`
	Domain    string    `json:"domain"`
	ClientIP  string    `json:"client_ip"`
	Action    string    `json:"action"`
	CreatedAt time.Time `json:"created_at"`
}

type RecentFilter struct {
	Since    time.Time
	Until    time.Time
	Limit    int
	Offset   int
	Action   string
	Domain   string
	ClientIP string
}

type TimeWindow struct {
	Since time.Time
	Until time.Time
}

type RecentPage struct {
	Items []QueryStat `json:"items"`
	Total int64       `json:"total"`
	Page  int         `json:"page"`
	Limit int         `json:"limit"`
}

type Repository interface {
	GetSummary(window TimeWindow) (*StatsSummary, error)
	GetTopDomains(window TimeWindow, limit int, action string) ([]TopDomain, error)
	GetRecentQueries(filter RecentFilter) (*RecentPage, error)
	GetTimeSeries(window TimeWindow) (*TimeSeriesStats, error)
	Close() error
}
