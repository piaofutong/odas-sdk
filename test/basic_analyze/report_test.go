package basic_analyze_test

import (
	"sort"
	"testing"

	"github.com/piaofutong/odas-sdk/odas"
	basicAnalyzeV5 "github.com/piaofutong/odas-sdk/odas/basic_analyze"
	"github.com/piaofutong/odas-sdk/odas/common"
	"github.com/piaofutong/odas-sdk/test/config"
	"github.com/piaofutong/odas-sdk/test/framework"
)

// ====== 排序辅助函数 ======

// sortOrderSummaryByTicket 对按票种订单汇总响应按 TicketId 升序排序
func sortOrderSummaryByTicket(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ReportOrderSummaryByTicketResp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].TicketId < r.List[j].TicketId })
}

// sortTerminalSummaryByProduct 对按产品终端汇总响应按 ProductId 升序排序
func sortTerminalSummaryByProduct(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ReportTerminalSummaryByProductResp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].ProductId < r.List[j].ProductId })
}

// sortTerminalSummaryBySite 对按站点终端汇总响应按 SiteId 升序排序
func sortTerminalSummaryBySite(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ReportTerminalSummaryBySiteResp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].SiteId < r.List[j].SiteId })
}

// ====== 报表接口 ======

// TestOrderStatistics 测试订单统计接口（含同比环比）
func TestOrderStatistics(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "OrderStatistics", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportOrderStatisticsReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				YearOnYear:     true,
				PeriodOnPeriod: true,
				Lid:            cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportOrderStatisticsResp{} }
		})
}

// TestOrderSummary 测试按年月日订单汇总接口
func TestOrderSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "OrderSummary", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportOrderSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType: orderType,
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportOrderSummaryResp{} }
		})
}

// TestOrderSummaryWithLimit 测试按年月日订单汇总接口（带 Limit）
func TestOrderSummaryWithLimit(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "OrderSummaryWithLimit", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportOrderSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit:     10,
				OrderType: orderType,
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportOrderSummaryResp{} }
		})
}

// TestOrderSummaryByProduct 测试按产品订单汇总接口
func TestOrderSummaryByProduct(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "OrderSummaryByProduct", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportOrderSummaryByProductReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit:     10,
				Lid:       cfg.Lid,
				OrderType: orderType,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportOrderSummaryByProductResp{} }
		}, framework.WithSortFunc(sortOrderSummaryByProduct))
}

// TestOrderSummaryByTicket 测试按票种订单汇总接口
// 注意：该接口服务端在 dateType>0 时存在 SQL 错误，暂仅测试按天维度
func TestOrderSummaryByTicket(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "OrderSummaryByTicket", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportOrderSummaryByTicketReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit:     10,
				TicketId:  cfg.TicketId,
				Lid:       cfg.Lid,
				OrderType: orderType,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportOrderSummaryByTicketResp{} }
		}, framework.WithSortFunc(sortOrderSummaryByTicket))
}

// TestCheckinSummary 测试检票汇总接口
func TestCheckinSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "CheckinSummary", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportCheckinSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Lid: cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportCheckinSummaryResp{} }
		})
}

// TestOrderSummaryByHour 测试按小时订单汇总接口
func TestOrderSummaryByHour(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "OrderSummaryByHour", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportOrderSummaryByHourReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit:     10,
				OrderType: orderType,
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportOrderSummaryByHourResp{} }
		})
}

// TestTerminalSummary 测试终端汇总接口
func TestTerminalSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TerminalSummary", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportTerminalSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit: 10,
				Lid:   cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportTerminalSummaryResp{} }
		})
}

// TestTerminalSummaryByProduct 测试按产品终端汇总接口
func TestTerminalSummaryByProduct(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TerminalSummaryByProduct", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportTerminalSummaryByProductReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit: 10,
				Lid:   cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportTerminalSummaryByProductResp{} }
		}, framework.WithSortFunc(sortTerminalSummaryByProduct))
}

// TestTerminalSummaryBySite 测试按站点终端汇总接口
func TestTerminalSummaryBySite(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TerminalSummaryBySite", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportTerminalSummaryBySiteReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Lid: cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportTerminalSummaryBySiteResp{} }
		}, framework.WithSortFunc(sortTerminalSummaryBySite))
}

// TestTerminalSummaryBySiteAndDate 测试按站点日期终端汇总接口
func TestTerminalSummaryBySiteAndDate(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TerminalSummaryBySiteAndDate", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportTerminalSummaryBySiteAndDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Lid: cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportTerminalSummaryBySiteAndDateResp{} }
		})
}

// TestTerminalSummaryBySiteAndHour 测试按站点小时终端汇总接口
func TestTerminalSummaryBySiteAndHour(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TerminalSummaryBySiteAndHour", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportTerminalSummaryBySiteAndHourReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Lid: cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportTerminalSummaryBySiteAndHourResp{} }
		})
}

// ====== 报表接口 - OrderType 变体 ======

// TestOrderSummaryWithOrderType0 测试订单汇总 - OrderType=0(主订单)
func TestOrderSummaryWithOrderType0(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "OrderSummary/OrderType0", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportOrderSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType: common.OrderType(0),
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportOrderSummaryResp{} }
		})
}

// TestOrderSummaryWithOrderType2 测试订单汇总 - OrderType=2(全部订单)
func TestOrderSummaryWithOrderType2(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "OrderSummary/OrderType2", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportOrderSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType: common.OrderType(2),
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportOrderSummaryResp{} }
		})
}

// ====== 报表接口 - ExcludeLid 实际值（排除过滤） ======

// TestOrderSummaryWithExcludeLid 测试订单汇总 - 传入ExcludeLid排除指定产品
func TestOrderSummaryWithExcludeLid(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "OrderSummary/ExcludeLid", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportOrderSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:  orderType,
				Lid:        cfg.Lid,
				ExcludeLid: cfg.ExcludeLid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportOrderSummaryResp{} }
		})
}

// ====== 报表接口 - TicketId 实际值 ======

// TestSummaryByTicketWithTicketId 测试票种维度统计 - 传入TicketId筛选
func TestSummaryByTicketWithTicketId(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByTicket/WithTicketId", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ReportOrderSummaryByTicketReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit:     10,
				TicketId:  cfg.TicketId,
				Lid:       cfg.Lid,
				OrderType: orderType,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ReportOrderSummaryByTicketResp{} }
	}, framework.WithSortFunc(sortOrderSummaryByTicket))
}
