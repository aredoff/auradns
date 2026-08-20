package stats

import "time"

const maxChartPoints = 100

type TimeSeriesPoint struct {
	Time    string `json:"time"`
	Blocked int64  `json:"blocked"`
	Allowed int64  `json:"allowed"`
	Total   int64  `json:"total"`
}

type TimeSeriesStats struct {
	Interval string            `json:"interval"`
	Points   []TimeSeriesPoint `json:"points"`
}

func chooseInterval(since, until time.Time) string {
	hours := until.Sub(since).Hours()
	switch {
	case hours <= 2:
		return "minute"
	case hours <= 48:
		return "hour"
	case hours/24 <= maxChartPoints:
		return "day"
	default:
		return "week"
	}
}

func intervalBucket(interval string) (selectExpr, groupExpr string) {
	switch interval {
	case "minute":
		expr := "formatDateTime(toStartOfMinute(created_at, 'UTC'), '%Y-%m-%dT%H:%i:00Z')"
		return expr + " AS bucket", "bucket"
	case "hour":
		expr := "formatDateTime(toStartOfHour(created_at, 'UTC'), '%Y-%m-%dT%H:00:00Z')"
		return expr + " AS bucket", "bucket"
	case "week":
		expr := "formatDateTime(toStartOfWeek(created_at, 1, 'UTC'), '%Y-%m-%dT00:00:00Z')"
		return expr + " AS bucket", "bucket"
	default:
		expr := "formatDateTime(toStartOfDay(created_at, 'UTC'), '%Y-%m-%dT00:00:00Z')"
		return expr + " AS bucket", "bucket"
	}
}

func intervalStep(interval string) time.Duration {
	switch interval {
	case "minute":
		return time.Minute
	case "hour":
		return time.Hour
	case "week":
		return 7 * 24 * time.Hour
	default:
		return 24 * time.Hour
	}
}

func truncateToInterval(t time.Time, interval string) time.Time {
	t = t.UTC()
	switch interval {
	case "minute":
		return t.Truncate(time.Minute)
	case "hour":
		return t.Truncate(time.Hour)
	case "day":
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	case "week":
		weekday := int(t.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		midnight := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		return midnight.AddDate(0, 0, -(weekday - 1))
	default:
		return t
	}
}

func formatBucketTime(t time.Time, interval string) string {
	t = t.UTC()
	switch interval {
	case "minute":
		return t.Format("2006-01-02T15:04:00Z")
	case "hour":
		return t.Format("2006-01-02T15:00:00Z")
	default:
		return t.Format("2006-01-02T00:00:00Z")
	}
}

func generateBucketTimes(since, until time.Time, interval string) []time.Time {
	step := intervalStep(interval)
	start := truncateToInterval(since.UTC(), interval)
	until = until.UTC()
	var buckets []time.Time
	for t := start; t.Before(until); t = t.Add(step) {
		buckets = append(buckets, t)
	}
	return buckets
}

func fillTimeSeries(window TimeWindow, interval string, points []TimeSeriesPoint) []TimeSeriesPoint {
	byTime := make(map[string]TimeSeriesPoint, len(points))
	for _, p := range points {
		byTime[p.Time] = p
	}

	buckets := generateBucketTimes(window.Since, window.Until, interval)
	result := make([]TimeSeriesPoint, len(buckets))
	for i, t := range buckets {
		key := formatBucketTime(t, interval)
		if p, ok := byTime[key]; ok {
			result[i] = p
			continue
		}
		result[i] = TimeSeriesPoint{Time: key}
	}
	return result
}
