package stats

import (
	"testing"
	"time"
)

func TestChooseInterval(t *testing.T) {
	now := time.Now().UTC()

	tests := []struct {
		since    time.Duration
		expected string
	}{
		{time.Hour, "minute"},
		{90 * time.Minute, "minute"},
		{3 * time.Hour, "hour"},
		{24 * time.Hour, "hour"},
		{36 * time.Hour, "hour"},
		{72 * time.Hour, "day"},
		{7 * 24 * time.Hour, "day"},
		{30 * 24 * time.Hour, "day"},
		{90 * 24 * time.Hour, "day"},
		{200 * 24 * time.Hour, "week"},
	}

	for _, tt := range tests {
		until := now
		got := chooseInterval(now.Add(-tt.since), until)
		if got != tt.expected {
			t.Errorf("since %v: got %q, want %q", tt.since, got, tt.expected)
		}
	}
}

func TestGenerateBucketTimes_24h(t *testing.T) {
	until := time.Date(2026, 7, 12, 14, 0, 0, 0, time.UTC)
	since := until.Add(-24 * time.Hour)

	buckets := generateBucketTimes(since, until, "hour")
	if len(buckets) != 24 {
		t.Fatalf("expected 24 buckets, got %d", len(buckets))
	}
	if formatBucketTime(buckets[0], "hour") != "2026-07-11T14:00:00Z" {
		t.Fatalf("unexpected first bucket: %s", formatBucketTime(buckets[0], "hour"))
	}
}

func TestGenerateBucketTimes_1h(t *testing.T) {
	until := time.Date(2026, 7, 12, 14, 30, 0, 0, time.UTC)
	since := until.Add(-time.Hour)

	buckets := generateBucketTimes(since, until, "minute")
	if len(buckets) != 60 {
		t.Fatalf("expected 60 buckets, got %d", len(buckets))
	}
}

func TestGenerateBucketTimes_7d(t *testing.T) {
	until := time.Date(2026, 7, 13, 0, 0, 0, 0, time.UTC)
	since := until.Add(-7 * 24 * time.Hour)

	buckets := generateBucketTimes(since, until, "day")
	if len(buckets) != 7 {
		t.Fatalf("expected 7 buckets, got %d", len(buckets))
	}
}

func TestFillTimeSeries_24h(t *testing.T) {
	until := time.Date(2026, 7, 12, 14, 0, 0, 0, time.UTC)
	since := until.Add(-24 * time.Hour)
	window := TimeWindow{Since: since, Until: until}

	sparse := []TimeSeriesPoint{
		{Time: "2026-07-11T14:00:00Z", Blocked: 5, Allowed: 2, Total: 7},
		{Time: "2026-07-12T10:00:00Z", Blocked: 3, Allowed: 1, Total: 4},
	}

	filled := fillTimeSeries(window, "hour", sparse)
	if len(filled) != 24 {
		t.Fatalf("expected 24 points, got %d", len(filled))
	}

	nonZero := 0
	for _, p := range filled {
		if p.Total > 0 {
			nonZero++
		}
		if p.Total == 0 && (p.Blocked != 0 || p.Allowed != 0) {
			t.Fatalf("zero total with non-zero parts: %+v", p)
		}
	}
	if nonZero != 2 {
		t.Fatalf("expected 2 non-zero points, got %d", nonZero)
	}
}

func TestFillTimeSeries_7d(t *testing.T) {
	until := time.Date(2026, 7, 13, 0, 0, 0, 0, time.UTC)
	since := until.Add(-7 * 24 * time.Hour)
	window := TimeWindow{Since: since, Until: until}

	filled := fillTimeSeries(window, "day", nil)
	if len(filled) != 7 {
		t.Fatalf("expected 7 points, got %d", len(filled))
	}
	for _, p := range filled {
		if p.Blocked != 0 || p.Allowed != 0 || p.Total != 0 {
			t.Fatalf("expected zero point, got %+v", p)
		}
	}
}
