package config

import "time"

// DateType 常量 - 对应 ODAS API 的 dateType 参数
const (
	DateTypeDaily   = 0 // 按天（默认）
	DateTypeMonthly = 1 // 按月
	DateTypeYearly  = 2 // 按年
)

// TimeSpanScenario 时间跨度场景
type TimeSpanScenario struct {
	Name     string    // 场景名称，如 "按天-当天"
	DateType int64     // dateType 参数值
	Start    time.Time // 起始时间
	End      time.Time // 结束时间
}

// TimeSpanGenerator 延迟计算的时间跨度生成函数
type TimeSpanGenerator func() TimeSpanScenario

// DailyTimeSpanScenarios 按天维度的时间跨度场景
func DailyTimeSpanScenarios() []TimeSpanGenerator {
	return []TimeSpanGenerator{
		func() TimeSpanScenario {
			now := time.Now()
			today := now.Truncate(24 * time.Hour)
			return TimeSpanScenario{
				Name:     "按天-当天",
				DateType: DateTypeDaily,
				Start:    today.AddDate(0, 0, -1),           // 昨天 00:00:00
				End:      today.Add(-time.Second),            // 昨天 23:59:59
			}
		},
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:     "按天-7天",
				DateType: DateTypeDaily,
				Start:    now.AddDate(0, 0, -7),
				End:      now,
			}
		},
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:     "按天-30天",
				DateType: DateTypeDaily,
				Start:    now.AddDate(0, 0, -30),
				End:      now,
			}
		},
	}
}

// MonthlyTimeSpanScenarios 按月维度的时间跨度场景
func MonthlyTimeSpanScenarios() []TimeSpanGenerator {
	return []TimeSpanGenerator{
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:     "按月-当月",
				DateType: DateTypeMonthly,
				Start:    time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()),
				End:      now,
			}
		},
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:     "按月-上月",
				DateType: DateTypeMonthly,
				Start:    time.Date(now.Year(), now.Month()-1, 1, 0, 0, 0, 0, now.Location()),
				End:      time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Add(-time.Second),
			}
		},
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:     "按月-前三月",
				DateType: DateTypeMonthly,
				Start:    now.AddDate(0, -3, 0),
				End:      now,
			}
		},
	}
}

// YearlyTimeSpanScenarios 按年维度的时间跨度场景
func YearlyTimeSpanScenarios() []TimeSpanGenerator {
	return []TimeSpanGenerator{
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:     "按年-今年",
				DateType: DateTypeYearly,
				Start:    time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location()),
				End:      now,
			}
		},
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:     "按年-去年",
				DateType: DateTypeYearly,
				Start:    time.Date(now.Year()-1, 1, 1, 0, 0, 0, 0, now.Location()),
				End:      time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location()).Add(-time.Second),
			}
		},
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:     "按年-前两年",
				DateType: DateTypeYearly,
				Start:    now.AddDate(-2, 0, 0),
				End:      now,
			}
		},
	}
}

// AllTimeSpanScenarios 返回所有时间跨度场景（按天 + 按月 + 按年）
func AllTimeSpanScenarios() []TimeSpanGenerator {
	scenarios := make([]TimeSpanGenerator, 0)
	scenarios = append(scenarios, DailyTimeSpanScenarios()...)
	scenarios = append(scenarios, MonthlyTimeSpanScenarios()...)
	scenarios = append(scenarios, YearlyTimeSpanScenarios()...)
	return scenarios
}

// TimeRangeScenarios 返回简单的时间范围场景（不区分 dateType，适用于没有 dateType 参数的接口）
func TimeRangeScenarios() []TimeSpanGenerator {
	return []TimeSpanGenerator{
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:  "近7天",
				Start: now.AddDate(0, 0, -7),
				End:   now,
			}
		},
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:  "近30天",
				Start: now.AddDate(0, 0, -30),
				End:   now,
			}
		},
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:  "近一年",
				Start: now.AddDate(-1, 0, 0),
				End:   now,
			}
		},
	}
}

// TimeRangeScenariosLimited 返回受限的时间范围场景（不区分 dateType，适用于按天跨度不超过186天的接口）
func TimeRangeScenariosLimited() []TimeSpanGenerator {
	return []TimeSpanGenerator{
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:  "近7天",
				Start: now.AddDate(0, 0, -7),
				End:   now,
			}
		},
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:  "近30天",
				Start: now.AddDate(0, 0, -30),
				End:   now,
			}
		},
		func() TimeSpanScenario {
			now := time.Now()
			return TimeSpanScenario{
				Name:  "近180天",
				Start: now.AddDate(0, 0, -180),
				End:   now,
			}
		},
	}
}
