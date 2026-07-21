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

// sortProductByTicket 对按票种产品统计响应按 TicketId 升序排序
func sortProductByTicket(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ProductSummaryByTicketResp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].TicketId < r.List[j].TicketId })
}

// sortProductByTicketAndDay 对按票种日期统计响应先按 Date 再按 TicketId 升序排序
func sortProductByTicketAndDay(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ProductSummaryByTicketAndDayResp)
	sort.Slice(r.List, func(i, j int) bool {
		if r.List[i].Date != r.List[j].Date {
			return r.List[i].Date < r.List[j].Date
		}
		return r.List[i].TicketId < r.List[j].TicketId
	})
}

// sortProductByTicketAndChannel 对按票种渠道统计响应先按 TicketId 再按 ChannelId 升序排序
func sortProductByTicketAndChannel(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ProductSummaryByTicketAndChannelResp)
	sort.Slice(r.List, func(i, j int) bool {
		if r.List[i].TicketId != r.List[j].TicketId {
			return r.List[i].TicketId < r.List[j].TicketId
		}
		return r.List[i].ChannelId < r.List[j].ChannelId
	})
}

// sortOrderSummaryByProduct 对按产品订单汇总响应按 Lid 升序排序
func sortOrderSummaryByProduct(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ReportOrderSummaryByProductResp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].Lid < r.List[j].Lid })
}

// ====== 产品接口 ======

// TestSummaryByTicket 测试票维度票数据列表统计接口
func TestSummaryByTicket(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByTicket", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ProductSummaryByTicketReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Page:      1,
				PageSize:  10,
				Lid:       cfg.Lid,
				OrderType: orderType,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ProductSummaryByTicketResp{} }
		}, framework.WithSortFunc(sortProductByTicket))
}

// TestSummaryByTicketAndChannel 测试票渠道数据统计接口
func TestSummaryByTicketAndChannel(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByTicketAndChannel", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ProductSummaryByTicketAndChannelReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				TicketId: cfg.TicketId,
				Lid:      cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ProductSummaryByTicketAndChannelResp{} }
		}, framework.WithSortFunc(sortProductByTicketAndChannel))
}

// TestSummaryByTicketAndDay 测试票日期数据统计接口
func TestSummaryByTicketAndDay(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByTicketAndDay", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ProductSummaryByTicketAndDayReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				TicketId: cfg.TicketId,
				Lid:      cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ProductSummaryByTicketAndDayResp{} }
		}, framework.WithSortFunc(sortProductByTicketAndDay))
}

// ====== 产品接口 - TicketId 实际值 ======

// TestSummaryByTicketAndChannelWithTicketId 测试票渠道统计 - 传入TicketId筛选
func TestSummaryByTicketAndChannelWithTicketId(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByTicketAndChannel/WithTicketId", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ProductSummaryByTicketAndChannelReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				TicketId: cfg.TicketId,
				Lid:      cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ProductSummaryByTicketAndChannelResp{} }
		}, framework.WithSortFunc(sortProductByTicketAndChannel))
}
