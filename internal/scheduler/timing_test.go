package scheduler

import (
	"testing"
	"time"
)

func TestParseCrontabAndMatch(t *testing.T) {
	timing, err := ParseCrontab("50 21 * * 1-5")
	if err != nil {
		t.Fatalf("ParseCrontab failed: %v", err)
	}
	// 2026-11-25 是星期三 (Weekday=3)
	hit := time.Date(2026, 11, 25, 21, 50, 0, 0, time.Local)
	if !MatchesTiming(timing, hit) {
		t.Fatalf("expected %v to match 50 21 * * 1-5", hit)
	}
	miss := time.Date(2026, 11, 25, 21, 51, 0, 0, time.Local)
	if MatchesTiming(timing, miss) {
		t.Fatalf("expected %v not to match", miss)
	}
}
