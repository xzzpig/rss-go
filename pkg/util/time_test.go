package util

import (
	"testing"
	"time"
)

func TestParseRelativeDate(t *testing.T) {
	now := time.Now()

	// 星期几日期计算逻辑，根据当前星期几计算特定星期几的日期
	weekdayFuncMap := map[int]func(time.Time) time.Time{
		// 计算周一日期
		1: func(now time.Time) time.Time {
			weekday := int(now.Weekday())
			days := 0
			if weekday == 0 { // 周日
				days = 1
			} else if weekday == 1 { // 周一
				days = -7 // 返回上周一
			} else { // 其他日子
				days = -(weekday - 1) // 返回本周一
			}
			return now.AddDate(0, 0, days)
		},
		// 计算周二日期
		2: func(now time.Time) time.Time {
			weekday := int(now.Weekday())
			days := 0
			if weekday == 0 { // 周日
				days = 2
			} else if weekday == 1 { // 周一
				days = 1
			} else if weekday == 2 { // 周二
				days = -7 // 返回上周二
			} else { // 其他日子
				days = -(weekday - 2) // 返回本周二
			}
			return now.AddDate(0, 0, days)
		},
		// 计算周日日期
		7: func(now time.Time) time.Time {
			weekday := int(now.Weekday())
			days := 0
			if weekday == 0 { // 周日
				days = -7 // 返回上周日
			} else { // 其他日子
				days = -(weekday) // 返回本周日
			}
			return now.AddDate(0, 0, days)
		},
	}

	type testCase struct {
		name     string
		input    string
		expected time.Time
	}

	// 根据基准时间和时间偏移量计算期望时间
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	yesterday := midnight.AddDate(0, 0, -1)
	dayBeforeYesterday := midnight.AddDate(0, 0, -2)
	tomorrow := midnight.AddDate(0, 0, 1)

	monday := weekdayFuncMap[1](now)
	mondayMidnight := time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, monday.Location())

	tuesday := weekdayFuncMap[2](now)
	tuesdayMidnight := time.Date(tuesday.Year(), tuesday.Month(), tuesday.Day(), 0, 0, 0, 0, tuesday.Location())

	sunday := weekdayFuncMap[7](now)
	sundayMidnight := time.Date(sunday.Year(), sunday.Month(), sunday.Day(), 0, 0, 0, 0, sunday.Location())

	// 测试用例集合
	testCases := []testCase{
		// 秒级相对日期测试
		{name: "s秒钟前", input: "10秒前", expected: now.Add(-10 * time.Second)},

		// 分钟级相对日期测试
		{name: "m分钟前", input: "10分钟前", expected: now.Add(-10 * time.Minute)},
		{name: "m分鐘前", input: "10分鐘前", expected: now.Add(-10 * time.Minute)},
		{name: "m分钟后", input: "10分钟后", expected: now.Add(10 * time.Minute)},
		{name: "a minute ago", input: "a minute ago", expected: now.Add(-1 * time.Minute)},
		{name: "s minutes ago", input: "10 minutes ago", expected: now.Add(-10 * time.Minute)},
		{name: "s mins ago", input: "10 mins ago", expected: now.Add(-10 * time.Minute)},
		{name: "in s minutes", input: "in 10 minutes", expected: now.Add(10 * time.Minute)},

		// 小时级相对日期测试
		{name: "in an hour", input: "in an hour", expected: now.Add(1 * time.Hour)},
		{name: "H小时前", input: "10小时前", expected: now.Add(-10 * time.Hour)},
		{name: "H个小时前", input: "10个小时前", expected: now.Add(-10 * time.Hour)},

		// 天级相对日期测试
		{name: "D天前", input: "10天前", expected: now.AddDate(0, 0, -10)},

		// 周级相对日期测试
		{name: "W周前", input: "10周前", expected: now.AddDate(0, 0, -70)},
		{name: "W星期前", input: "10星期前", expected: now.AddDate(0, 0, -70)},
		{name: "W个星期前", input: "10个星期前", expected: now.AddDate(0, 0, -70)},

		// 月级相对日期测试
		{name: "M月前", input: "1月前", expected: now.AddDate(0, -1, 0)},
		{name: "M个月前", input: "1个月前", expected: now.AddDate(0, -1, 0)},

		// 年级相对日期测试
		{name: "Y年前", input: "1年前", expected: now.AddDate(-1, 0, 0)},

		// 混合单位相对日期测试
		{name: "Y年M个月前", input: "1年1个月前", expected: now.AddDate(-1, -1, 0)},
		{name: "D天H小时前", input: "1天1小时前", expected: now.AddDate(0, 0, -1).Add(-1 * time.Hour)},
		{name: "H小时m分钟s秒钟前", input: "1小时1分钟1秒钟前", expected: now.Add(-1*time.Hour - 1*time.Minute - 1*time.Second)},
		{name: "Dd Hh mm ss ago", input: "1d 1h 1m 1s ago", expected: now.AddDate(0, 0, -1).Add(-1*time.Hour - 1*time.Minute - 1*time.Second)},
		{name: "H小时m分钟s秒钟后", input: "1小时1分钟1秒钟后", expected: now.Add(1*time.Hour + 1*time.Minute + 1*time.Second)},

		// 特殊词测试
		{name: "今天", input: "今天", expected: midnight},
		{name: "Today H:m", input: "Today 08:00", expected: midnight.Add(8 * time.Hour)},
		{name: "Today, h:m a", input: "Today, 8:00 pm", expected: midnight.Add(20 * time.Hour)},
		{name: "TDA H:m:s", input: "TDA 08:00:00", expected: midnight.Add(8 * time.Hour)},
		{name: "今天 H:m", input: "今天 08:00", expected: midnight.Add(8 * time.Hour)},
		{name: "今天H点m分", input: "今天8点0分", expected: midnight.Add(8 * time.Hour)},
		{name: "昨日H点m分s秒", input: "昨日20时0分0秒", expected: yesterday.Add(20 * time.Hour)},
		{name: "前天 H:m", input: "前天 20:00", expected: dayBeforeYesterday.Add(20 * time.Hour)},
		{name: "明天 H:m", input: "明天 20:00", expected: tomorrow.Add(20 * time.Hour)},

		// 星期几测试
		{name: "星期几 h:m", input: "星期一 8:00", expected: mondayMidnight.Add(8 * time.Hour)},
		{name: "周几 h:m", input: "周二 8:00", expected: tuesdayMidnight.Add(8 * time.Hour)},
		{name: "星期天 h:m", input: "星期天 8:00", expected: sundayMidnight.Add(8 * time.Hour)},
	}

	// 遍历执行所有测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ParseRelativeDate(tc.input)

			// 允许1秒的误差
			allowedDelta := time.Second
			diff := result.Sub(tc.expected)
			if diff < -allowedDelta || diff > allowedDelta {
				t.Errorf("解析 %s 失败, 期望: %v, 实际: %v, 差值: %v", tc.input, tc.expected, result, diff)
			}
		})
	}

	// 单独测试无效输入的情况
	t.Run("Invalid", func(t *testing.T) {
		result := ParseRelativeDate("RSS-GO")
		if !result.IsZero() {
			t.Errorf("解析无效输入失败, 期望: 0, 实际: %v", result)
		}
	})
}
