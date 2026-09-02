package inout_test

import (
	"os"
	"strings"
	"testing"

	"github.com/piaofutong/odas-sdk/odas"
	"github.com/piaofutong/odas-sdk/odas/common"
	inoutV5 "github.com/piaofutong/odas-sdk/odas/inout"
	"github.com/piaofutong/odas-sdk/test/config"
	"github.com/piaofutong/odas-sdk/test/framework"
)

var (
	dualIAM *framework.DualIAM
	cfg     *config.TestConfig
)

func TestMain(m *testing.M) {
	cfg = config.DefaultConfig()
	dualIAM = framework.NewDualIAM(cfg)
	os.Exit(m.Run())
}

// ====== 统计查询接口 ======

// TestSummaryByDate 测试按日期维度统计出入园数据接口（多时间范围）
func TestSummaryByDate(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByDate", config.TimeRangeScenariosLimited(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryByDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Sid:   cfg.Sid,
				},
				Gid:     cfg.Gid,
				NoAmend: false,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryByDateResp{} }
		})
}

// TestSummary 测试按时间维度统计出入园数据接口（多时间范围）
func TestSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "Summary", config.TimeRangeScenariosLimited(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Sid:   cfg.Sid,
				},
				Gid:     cfg.Gid,
				NoAmend: false,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryResp{} }
		})
}

// TestSummaryNoSid 测试按时间维度统计出入园数据接口 - 不传Sid
func TestSummaryNoSid(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryNoSid", config.TimeRangeScenariosLimited(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					// Sid 不传，使用 token 自带的 sid
				},
				Gid:     cfg.Gid,
				NoAmend: false,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryResp{} }
		})
}

// TestSummarySidMismatch 测试按时间维度统计出入园数据接口 - Sid和gid权限不匹配
func TestSummarySidMismatch(t *testing.T) {
	req := &inoutV5.StatSummaryReq{
		Request: &common.PassedTimeSpanRequest{
			Start: cfg.StartTime,
			End:   cfg.EndTime,
			Sid:   []int64{33850},
		},
		Gid:     cfg.Gid,
		NoAmend: false,
	}

	respA := &inoutV5.StatSummaryResp{}
	err := dualIAM.A.Do(req, respA, odas.WithToken(dualIAM.TokenA))
	if err == nil {
		t.Fatal("测试失败，请求成功但应该失败原因为：供应商权限校验未通过")
	}

	if !strings.Contains(err.Error(), "供应商权限校验未通过") {
		t.Fatalf("测试失败，错误不匹配(%v != 供应商权限校验未通过)", err.Error())
	}
}

// TestTodaySummary 测试今日出入园汇总数据接口
func TestTodaySummary(t *testing.T) {
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name: "TodaySummary",
		Request: &inoutV5.StatTodaySummaryReq{
			Sid:     cfg.Sid,
			Gid:     cfg.Gid,
			NoAmend: false,
		},
		NewResp: func() interface{} { return &inoutV5.StatTodaySummaryResp{} },
	})
}

// TestSummaryByDateWithNoAmend 测试按日期维度统计 - NoAmend=true（返回原始数据，不含修订）
func TestSummaryByDateWithNoAmend(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByDate/NoAmend", config.TimeRangeScenariosLimited(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryByDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Sid:   cfg.Sid,
				},
				Gid:     cfg.Gid,
				NoAmend: true,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryByDateResp{} }
		})
}

// TestSummaryWithNoAmend 测试按时间维度统计 - NoAmend=true（返回原始数据，不含修订）
func TestSummaryWithNoAmend(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "Summary/NoAmend", config.TimeRangeScenariosLimited(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Sid:   cfg.Sid,
				},
				Gid:     cfg.Gid,
				NoAmend: true,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryResp{} }
		})
}

// TestTodaySummaryWithNoAmend 测试今日出入园汇总 - NoAmend=true（返回原始数据，不含修订）
func TestTodaySummaryWithNoAmend(t *testing.T) {
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name: "TodaySummary/NoAmend",
		Request: &inoutV5.StatTodaySummaryReq{
			Sid:     cfg.Sid,
			Gid:     cfg.Gid,
			NoAmend: true,
		},
		NewResp: func() interface{} { return &inoutV5.StatTodaySummaryResp{} },
	})
}

// ====== 补充测试：ReplaceBySource 入园数据源切换场景 ======

// TestSummaryWithReplaceBySource 测试按时间维度统计 - ReplaceBySource=1（入园数据切换为r_report检票数据表）
func TestSummaryWithReplaceBySource(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "Summary/ReplaceBySource", config.TimeRangeScenariosLimited(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Sid:   cfg.Sid,
				},
				Gid:             cfg.Gid,
				ReplaceBySource: 1,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryResp{} }
		})
}

// TestSummaryByDateWithReplaceBySource 测试按日期维度统计 - ReplaceBySource=1（入园数据切换为r_report检票数据表）
func TestSummaryByDateWithReplaceBySource(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByDate/ReplaceBySource", config.TimeRangeScenariosLimited(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryByDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Sid:   cfg.Sid,
				},
				Gid:             cfg.Gid,
				ReplaceBySource: 1,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryByDateResp{} }
		})
}

// TestTodaySummaryWithReplaceBySource 测试今日出入园汇总 - ReplaceBySource=1（入园数据切换为r_report检票数据表）
func TestTodaySummaryWithReplaceBySource(t *testing.T) {
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name: "TodaySummary/ReplaceBySource",
		Request: &inoutV5.StatTodaySummaryReq{
			Sid:             cfg.Sid,
			Gid:             cfg.Gid,
			ReplaceBySource: 1,
		},
		NewResp: func() interface{} { return &inoutV5.StatTodaySummaryResp{} },
	})
}

// ====== 补充测试：dateType 变体场景 ======

// TestSummaryByDateWithDateType 测试按日期维度统计 - dateType=1(按月)
func TestSummaryByDateWithDateType(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByDate/Monthly", config.MonthlyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryByDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Gid:     cfg.Gid,
				NoAmend: false,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryByDateResp{} }
		})
}

// TestSummaryByDateWithDateTypeYearly 测试按日期维度统计 - dateType=2(按年)
func TestSummaryByDateWithDateTypeYearly(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByDate/Yearly", config.YearlyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryByDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Gid:     cfg.Gid,
				NoAmend: false,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryByDateResp{} }
		})
}

// TestSummaryWithDateType 测试按时间维度统计 - dateType=1(按月)
func TestSummaryWithDateType(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "Summary/Monthly", config.MonthlyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Gid:     cfg.Gid,
				NoAmend: false,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryResp{} }
		})
}

// TestSummaryWithDateTypeYearly 测试按时间维度统计 - dateType=2(按年)
func TestSummaryWithDateTypeYearly(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "Summary/Yearly", config.YearlyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &inoutV5.StatSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Gid:     cfg.Gid,
				NoAmend: false,
			}
			return req, func() interface{} { return &inoutV5.StatSummaryResp{} }
		})
}
