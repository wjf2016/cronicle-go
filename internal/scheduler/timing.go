package scheduler

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"cronicle-go/internal/model"
)

// MatchesTiming 判断给定时间点是否命中 Event 的 Timing 规则（与 Cronicle 原版逻辑一致）
func MatchesTiming(timing *model.Timing, t time.Time) bool {
	if timing == nil {
		return false
	}
	if len(timing.Minutes) > 0 && !containsInt(timing.Minutes, t.Minute()) {
		return false
	}
	if len(timing.Hours) > 0 && !containsInt(timing.Hours, t.Hour()) {
		return false
	}
	if len(timing.Weekdays) > 0 && !containsInt(timing.Weekdays, int(t.Weekday())) {
		return false
	}
	if len(timing.Days) > 0 && !containsInt(timing.Days, t.Day()) {
		return false
	}
	if len(timing.Months) > 0 && !containsInt(timing.Months, int(t.Month())) {
		return false
	}
	if len(timing.Years) > 0 && !containsInt(timing.Years, t.Year()) {
		return false
	}
	return true
}

func containsInt(slice []int, target int) bool {
	for _, v := range slice {
		if v == target {
			return true
		}
	}
	return false
}

// ParseCrontab 将标准 5 段式 Crontab 表达式解析为 Cronicle Timing 结构
func ParseCrontab(expr string) (*model.Timing, error) {
	fields := strings.Fields(strings.TrimSpace(expr))
	if len(fields) != 5 {
		return nil, fmt.Errorf("crontab 表达式必须包含 5 个字段（分 时 日 月 周），实际为 %d 个", len(fields))
	}

	mins, err := parseCronField(fields[0], 0, 59, nil)
	if err != nil {
		return nil, fmt.Errorf("分钟字段无效: %w", err)
	}
	hours, err := parseCronField(fields[1], 0, 23, nil)
	if err != nil {
		return nil, fmt.Errorf("小时字段无效: %w", err)
	}
	days, err := parseCronField(fields[2], 1, 31, nil)
	if err != nil {
		return nil, fmt.Errorf("日期字段无效: %w", err)
	}
	monthAliases := map[string]int{
		"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
		"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
	}
	months, err := parseCronField(fields[3], 1, 12, monthAliases)
	if err != nil {
		return nil, fmt.Errorf("月份字段无效: %w", err)
	}
	dowAliases := map[string]int{
		"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6,
	}
	weekdays, err := parseCronField(fields[4], 0, 7, dowAliases)
	if err != nil {
		return nil, fmt.Errorf("星期字段无效: %w", err)
	}
	// 将 7 归一化为 0 (Sunday) 并去重
	if len(weekdays) > 0 {
		seen := map[int]bool{}
		var norm []int
		for _, d := range weekdays {
			if d == 7 {
				d = 0
			}
			if !seen[d] {
				seen[d] = true
				norm = append(norm, d)
			}
		}
		weekdays = norm
	}

	return &model.Timing{
		Minutes:  mins,
		Hours:    hours,
		Days:     days,
		Months:   months,
		Weekdays: weekdays,
	}, nil
}

func parseCronField(field string, minVal, maxVal int, aliases map[string]int) ([]int, error) {
	field = strings.ToLower(strings.TrimSpace(field))
	if field == "*" {
		return nil, nil
	}
	seen := map[int]bool{}
	var result []int

	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		step := 1
		if strings.Contains(part, "/") {
			halves := strings.SplitN(part, "/", 2)
			part = halves[0]
			s, err := strconv.Atoi(halves[1])
			if err != nil || s <= 0 {
				return nil, fmt.Errorf("非法步长 %q", halves[1])
			}
			step = s
		}

		var start, end int
		if part == "*" {
			start, end = minVal, maxVal
		} else if strings.Contains(part, "-") {
			bounds := strings.SplitN(part, "-", 2)
			var err error
			start, err = parseCronAtom(bounds[0], minVal, maxVal, aliases)
			if err != nil {
				return nil, err
			}
			end, err = parseCronAtom(bounds[1], minVal, maxVal, aliases)
			if err != nil {
				return nil, err
			}
			if end < start {
				return nil, fmt.Errorf("范围起止倒置: %s", part)
			}
		} else {
			v, err := parseCronAtom(part, minVal, maxVal, aliases)
			if err != nil {
				return nil, err
			}
			start, end = v, v
		}

		for v := start; v <= end; v += step {
			if !seen[v] {
				seen[v] = true
				result = append(result, v)
			}
		}
	}
	return result, nil
}

func parseCronAtom(s string, minVal, maxVal int, aliases map[string]int) (int, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if aliases != nil {
		if v, ok := aliases[s]; ok {
			return v, nil
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < minVal || v > maxVal {
		return 0, fmt.Errorf("值 %q 超出范围 [%d, %d]", s, minVal, maxVal)
	}
	return v, nil
}
