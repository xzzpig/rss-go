package util

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

type word struct {
	startAt func(time.Time) time.Time
	regExp  *regexp.Regexp
}

type pattern struct {
	unit   string
	regExp *regexp.Regexp
}

var words = []word{
	{
		// 今天/today
		startAt: func(now time.Time) time.Time {
			return now
		},
		regExp: regexp.MustCompile(`^(?i)(?:今[天日]|to?day?|tda)(.*)$`),
	},
	{
		// 昨天/yesterday
		startAt: func(now time.Time) time.Time {
			return now.AddDate(0, 0, -1)
		},
		regExp: regexp.MustCompile(`^(?i)(?:昨[天日]|y(?:ester)?day?)(.*)$`),
	},
	{
		// 前天/day before yesterday
		startAt: func(now time.Time) time.Time {
			return now.AddDate(0, 0, -2)
		},
		regExp: regexp.MustCompile(`^(?i)(?:前天|(?:the)?d(?:ay)?b(?:eforeyesterda)?y)(.*)$`),
	},
	{
		// 周一/星期一/Monday
		startAt: func(now time.Time) time.Time {
			// 获取当前是星期几 (0=周日, 1=周一, ..., 6=周六)
			weekday := int(now.Weekday())
			// 计算到下一个周一的天数
			days := 0
			if weekday == 0 { // 如果今天是周日
				days = 1
			} else if weekday == 1 { // 如果今天是周一
				days = -7 // 返回上周一
			} else { // 其他日子
				days = -(weekday - 1) // 返回本周一
			}
			return now.AddDate(0, 0, days)
		},
		regExp: regexp.MustCompile(`^(?i)(?:周|星期)一(.*)$`),
	},
	{
		// 周二/星期二/Tuesday
		startAt: func(now time.Time) time.Time {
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
		regExp: regexp.MustCompile(`^(?i)(?:周|星期)二(.*)$`),
	},
	{
		// 周三/星期三/Wednesday
		startAt: func(now time.Time) time.Time {
			weekday := int(now.Weekday())
			days := 0
			if weekday == 0 { // 周日
				days = 3
			} else if weekday <= 2 { // 周一、周二
				days = 3 - weekday
			} else if weekday == 3 { // 周三
				days = -7 // 返回上周三
			} else { // 其他日子
				days = -(weekday - 3) // 返回本周三
			}
			return now.AddDate(0, 0, days)
		},
		regExp: regexp.MustCompile(`^(?i)(?:周|星期)三(.*)$`),
	},
	{
		// 周四/星期四/Thursday
		startAt: func(now time.Time) time.Time {
			weekday := int(now.Weekday())
			days := 0
			if weekday == 0 { // 周日
				days = 4
			} else if weekday <= 3 { // 周一、周二、周三
				days = 4 - weekday
			} else if weekday == 4 { // 周四
				days = -7 // 返回上周四
			} else { // 其他日子
				days = -(weekday - 4) // 返回本周四
			}
			return now.AddDate(0, 0, days)
		},
		regExp: regexp.MustCompile(`^(?i)(?:周|星期)四(.*)$`),
	},
	{
		// 周五/星期五/Friday
		startAt: func(now time.Time) time.Time {
			weekday := int(now.Weekday())
			days := 0
			if weekday == 0 { // 周日
				days = 5
			} else if weekday <= 4 { // 周一至周四
				days = 5 - weekday
			} else if weekday == 5 { // 周五
				days = -7 // 返回上周五
			} else { // 其他日子
				days = -(weekday - 5) // 返回本周五
			}
			return now.AddDate(0, 0, days)
		},
		regExp: regexp.MustCompile(`^(?i)(?:周|星期)五(.*)$`),
	},
	{
		// 周六/星期六/Saturday
		startAt: func(now time.Time) time.Time {
			weekday := int(now.Weekday())
			days := 0
			if weekday == 0 { // 周日
				days = 6
			} else if weekday <= 5 { // 周一至周五
				days = 6 - weekday
			} else if weekday == 6 { // 周六
				days = -7 // 返回上周六
			}
			return now.AddDate(0, 0, days)
		},
		regExp: regexp.MustCompile(`^(?i)(?:周|星期)六(.*)$`),
	},
	{
		// 周日/星期天/星期日/Sunday
		startAt: func(now time.Time) time.Time {
			weekday := int(now.Weekday())
			days := 0
			if weekday == 0 { // 周日
				days = -7 // 返回上周日
			} else { // 其他日子
				days = -(weekday) // 返回本周日
			}
			return now.AddDate(0, 0, days)
		},
		regExp: regexp.MustCompile(`^(?i)(?:周|星期)[天日](.*)$`),
	},
	{
		// 明天/tomorrow
		startAt: func(now time.Time) time.Time {
			return now.AddDate(0, 0, 1)
		},
		regExp: regexp.MustCompile(`^(?i)(?:明[天日]|tomorrow)(.*)$`),
	},
	{
		// 后天/day after tomorrow
		startAt: func(now time.Time) time.Time {
			return now.AddDate(0, 0, 2)
		},
		regExp: regexp.MustCompile(`^(?i)(?:[后後][天日]|(?:the)?d(?:ay)?a(?:fter)?t(?:omrrow)?)(.*)$`),
	},
}

var patterns = []pattern{
	{
		unit:   "years",
		regExp: regexp.MustCompile(`(\d+)(?:年|y(?:ea)?rs?)`),
	},
	{
		unit:   "months",
		regExp: regexp.MustCompile(`(\d+)(?:[个個]?月|months?)`),
	},
	{
		unit:   "weeks",
		regExp: regexp.MustCompile(`(\d+)(?:周|[个個]?星期|weeks?)`),
	},
	{
		unit:   "days",
		regExp: regexp.MustCompile(`(\d+)(?:天|日|d(?:ay)?s?)`),
	},
	{
		unit:   "hours",
		regExp: regexp.MustCompile(`(\d+)(?:[个個]?(?:小?[时時]|[点點])|h(?:(?:ou)?r)?s?)`),
	},
	{
		unit:   "minutes",
		regExp: regexp.MustCompile(`(\d+)(?:分[鐘钟]?|m(?:in(?:ute)?)?s?)`),
	},
	{
		unit:   "seconds",
		regExp: regexp.MustCompile(`(\d+)(?:秒[鐘钟]?|s(?:ec(?:ond)?)?s?)`),
	},
}

// 预处理日期字符串
func toDate(date string) string {
	date = strings.ToLower(date)
	date = strings.ReplaceAll(date, "a ", "1 ")
	date = strings.ReplaceAll(date, "an ", "1 ")
	date = strings.ReplaceAll(date, " a ", " 1 ")
	date = strings.ReplaceAll(date, " an ", " 1 ")
	date = strings.ReplaceAll(date, "几", "3")
	date = strings.ReplaceAll(date, "幾", "3")
	date = strings.ReplaceAll(date, " ", "")
	date = strings.ReplaceAll(date, ",", "")
	return date
}

// 处理时间单位并计算时间
func toDurations(matches []string) map[string]int {
	durations := make(map[string]int)

	for _, match := range matches {
		for _, p := range patterns {
			submatch := p.regExp.FindStringSubmatch(match)
			if submatch != nil {
				val, _ := strconv.Atoi(submatch[1])
				durations[p.unit] = val
				break
			}
		}
	}
	return durations
}

// ParseRelativeDate 解析相对日期文本为time.Time
func ParseRelativeDate(date string) time.Time {
	// 处理空字符串
	if date == "" {
		return time.Time{}
	}

	// 预处理日期字符串
	origDate := date // 保存原始日期字符串用于后续处理
	theDate := toDate(date)
	now := time.Now()

	// 处理简单的"刚刚"情况
	if theDate == "刚刚" {
		return now
	}

	// 特殊日期词 + 时间的情况，如"今天 20:00"
	for _, w := range words {
		// 使用原始日期字符串检查特殊词+时间格式
		specialTimeRegex := regexp.MustCompile(`^(?i)(?:` + w.regExp.String()[1:len(w.regExp.String())-5] + `)[\s,]+(.+)$`)
		matches := specialTimeRegex.FindStringSubmatch(origDate)
		if len(matches) > 1 {
			baseDate := w.startAt(now)
			baseTime := time.Date(baseDate.Year(), baseDate.Month(), baseDate.Day(), 0, 0, 0, 0, baseDate.Location())

			// 处理时间部分
			timeStr := matches[1]

			// 处理 "8:00 pm" 格式
			pmRegex := regexp.MustCompile(`(?i)(.*?)\s*(a|p)m\s*$`)
			pmMatch := pmRegex.FindStringSubmatch(timeStr)
			if pmMatch != nil {
				timeStr = pmMatch[1]
				// 尝试解析时间
				timeRegex := regexp.MustCompile(`(\d+)[:.](\d+)(?:[:.](\d+))?`)
				timeMatch := timeRegex.FindStringSubmatch(timeStr)
				if timeMatch != nil {
					hour, _ := strconv.Atoi(timeMatch[1])
					minute, _ := strconv.Atoi(timeMatch[2])
					second := 0
					if len(timeMatch) > 3 && timeMatch[3] != "" {
						second, _ = strconv.Atoi(timeMatch[3])
					}

					// 调整为 AM/PM 时间
					if strings.ToLower(pmMatch[2]) == "p" && hour < 12 {
						hour += 12
					} else if strings.ToLower(pmMatch[2]) == "a" && hour == 12 {
						hour = 0
					}

					return time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(),
						hour, minute, second, 0, baseTime.Location())
				}
			}

			// 标准时间格式 "HH:MM:SS"
			standardRegex := regexp.MustCompile(`(\d+)[:.](\d+)(?:[:.](\d+))?`)
			standardMatch := standardRegex.FindStringSubmatch(timeStr)
			if standardMatch != nil {
				hour, _ := strconv.Atoi(standardMatch[1])
				minute, _ := strconv.Atoi(standardMatch[2])
				second := 0
				if len(standardMatch) > 3 && standardMatch[3] != "" {
					second, _ = strconv.Atoi(standardMatch[3])
				}

				return time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(),
					hour, minute, second, 0, baseTime.Location())
			}

			// 处理 "H点M分S秒" 格式
			chineseTimeRegex := regexp.MustCompile(`(\d+)(?:点|时|時)(?:(\d+)(?:分))?(?:(\d+)(?:秒))?`)
			chineseMatch := chineseTimeRegex.FindStringSubmatch(timeStr)
			if chineseMatch != nil {
				hour, _ := strconv.Atoi(chineseMatch[1])
				minute := 0
				second := 0
				if len(chineseMatch) > 2 && chineseMatch[2] != "" {
					minute, _ = strconv.Atoi(chineseMatch[2])
				}
				if len(chineseMatch) > 3 && chineseMatch[3] != "" {
					second, _ = strconv.Atoi(chineseMatch[3])
				}

				return time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(),
					hour, minute, second, 0, baseTime.Location())
			}
		}
	}

	// 使用符合 Go 语法的正则表达式
	// 将 "\d+年\d+月...\d+秒前" 分割成 ["\d+年", ..., "\d+秒前"]
	re := regexp.MustCompile(`(\D*\d+\D+)`)
	matches := re.FindAllString(theDate, -1)

	if matches != nil {
		// 获得最后的时间单元，如 "\d+秒前"
		lastMatch := matches[len(matches)-1]
		matches = matches[:len(matches)-1]

		// 处理 "前"、"以前"、"之前"、"ago" 结尾的表达式
		beforeRe := regexp.MustCompile(`(.*)(?:[之以]?前|ago)$`)
		beforeMatches := beforeRe.FindStringSubmatch(lastMatch)
		if beforeMatches != nil {
			matches = append(matches, beforeMatches[1])
			durations := toDurations(matches)

			// 计算总时间
			result := now

			// 计算年、月、周、日（使用 AddDate）
			if years, ok := durations["years"]; ok {
				result = result.AddDate(-years, 0, 0)
			}
			if months, ok := durations["months"]; ok {
				result = result.AddDate(0, -months, 0)
			}
			if weeks, ok := durations["weeks"]; ok {
				result = result.AddDate(0, 0, -7*weeks)
			}
			if days, ok := durations["days"]; ok {
				result = result.AddDate(0, 0, -days)
			}

			// 计算时、分、秒（使用 Add）
			if hours, ok := durations["hours"]; ok {
				result = result.Add(-time.Duration(hours) * time.Hour)
			}
			if minutes, ok := durations["minutes"]; ok {
				result = result.Add(-time.Duration(minutes) * time.Minute)
			}
			if seconds, ok := durations["seconds"]; ok {
				result = result.Add(-time.Duration(seconds) * time.Second)
			}

			return result
		}

		// 处理 "后"、"以后"、"之后"、"in" 开头的表达式
		afterRe := regexp.MustCompile(`(?:^in(.*)|(.*)[之以]?[后後])$`)
		afterMatches := afterRe.FindStringSubmatch(lastMatch)
		if afterMatches != nil {
			var capture string
			if afterMatches[1] != "" {
				capture = afterMatches[1]
			} else {
				capture = afterMatches[2]
			}
			matches = append(matches, capture)
			durations := toDurations(matches)

			// 计算总时间
			result := now

			// 计算年、月、周、日（使用 AddDate）
			if years, ok := durations["years"]; ok {
				result = result.AddDate(years, 0, 0)
			}
			if months, ok := durations["months"]; ok {
				result = result.AddDate(0, months, 0)
			}
			if weeks, ok := durations["weeks"]; ok {
				result = result.AddDate(0, 0, 7*weeks)
			}
			if days, ok := durations["days"]; ok {
				result = result.AddDate(0, 0, days)
			}

			// 计算时、分、秒（使用 Add）
			if hours, ok := durations["hours"]; ok {
				result = result.Add(time.Duration(hours) * time.Hour)
			}
			if minutes, ok := durations["minutes"]; ok {
				result = result.Add(time.Duration(minutes) * time.Minute)
			}
			if seconds, ok := durations["seconds"]; ok {
				result = result.Add(time.Duration(seconds) * time.Second)
			}

			return result
		}

		// 加回最后一个匹配，处理特殊词的情形
		matches = append(matches, lastMatch)

		// 处理特殊词开头的情形，如 "今天1点10分"
		if len(matches) > 0 {
			firstMatch := matches[0]
			matches = matches[1:]

			for _, w := range words {
				wordMatches := w.regExp.FindStringSubmatch(firstMatch)
				if wordMatches != nil {
					if len(wordMatches) > 1 && wordMatches[1] != "" {
						matches = append([]string{wordMatches[1]}, matches...)
					}

					// 取特殊词对应日期0点为起点，加上相应的时间长度
					baseDate := w.startAt(now)
					result := time.Date(baseDate.Year(), baseDate.Month(), baseDate.Day(), 0, 0, 0, 0, baseDate.Location())

					durations := toDurations(matches)

					if hours, ok := durations["hours"]; ok {
						result = result.Add(time.Duration(hours) * time.Hour)
					}
					if minutes, ok := durations["minutes"]; ok {
						result = result.Add(time.Duration(minutes) * time.Minute)
					}
					if seconds, ok := durations["seconds"]; ok {
						result = result.Add(time.Duration(seconds) * time.Second)
					}

					return result
				}
			}
		}
	} else {
		// 处理单纯的特殊词，如 "今天"、"明天" 等
		for _, w := range words {
			if w.regExp.MatchString(theDate) {
				baseDate := w.startAt(now)
				return time.Date(baseDate.Year(), baseDate.Month(), baseDate.Day(), 0, 0, 0, 0, baseDate.Location())
			}
		}
	}

	// 如果无法解析，返回零值时间
	return time.Time{}
}
