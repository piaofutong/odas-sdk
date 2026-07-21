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

// sortChannelByLevel1 对一级渠道响应按 ChannelLevel1Id 升序排序
func sortChannelByLevel1(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ChannelSummaryByLevel1Resp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].ChannelLevel1Id < r.List[j].ChannelLevel1Id })
}

// sortChannelByLevel2 对二级渠道响应按 ChannelLevel2Id 升序排序
func sortChannelByLevel2(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ChannelSummaryByLevel2Resp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].ChannelLevel2Id < r.List[j].ChannelLevel2Id })
}

// sortChannelByLevel1AndLevel1Name 对一级渠道（含名称）响应按 ChannelLevel1Id 升序排序
func sortChannelByLevel1AndLevel1Name(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ChannelSummaryByLevel1AndLevel1NameResp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].ChannelLevel1Id < r.List[j].ChannelLevel1Id })
}

// sortChannelByLevel2AndDay 对二级渠道按天响应先按 Date 再按 ChannelLevel2Id 升序排序
func sortChannelByLevel2AndDay(resp interface{}) {
	r := resp.(*basicAnalyzeV5.ChannelSummaryByLevel2AndDayResp)
	sort.Slice(r.List, func(i, j int) bool {
		if r.List[i].Date != r.List[j].Date {
			return r.List[i].Date < r.List[j].Date
		}
		return r.List[i].ChannelLevel2Id < r.List[j].ChannelLevel2Id
	})
}

// ====== 渠道接口 ======

// TestSummaryByLevel1 测试一级渠道数据统计接口
func TestSummaryByLevel1(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByLevel1", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ChannelSummaryByLevel1Req{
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
			return req, func() interface{} { return &basicAnalyzeV5.ChannelSummaryByLevel1Resp{} }
		}, framework.WithSortFunc(sortChannelByLevel1))
}

// TestSummaryByLevel2 测试二级渠道订单数据接口
func TestSummaryByLevel2(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByLevel2", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ChannelSummaryByLevel2Req{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit:           10,
				OrderType:       orderType,
				ChannelLevel1Id: 1,
				Lid:             cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ChannelSummaryByLevel2Resp{} }
		}, framework.WithSortFunc(sortChannelByLevel2))
}

// TestSummaryByLevel1AndLevel1Name 测试一级渠道数据统计（含渠道名称）接口
func TestSummaryByLevel1AndLevel1Name(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByLevel1AndLevel1Name", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ChannelSummaryByLevel1AndLevel1NameReq{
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
			return req, func() interface{} { return &basicAnalyzeV5.ChannelSummaryByLevel1AndLevel1NameResp{} }
		}, framework.WithSortFunc(sortChannelByLevel1AndLevel1Name))
}

// TestSummaryByLevel2AndDay 测试二级渠道按天统计数据接口
func TestSummaryByLevel2AndDay(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByLevel2AndDay", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ChannelSummaryByLevel2AndDayReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit:           10,
				OrderType:       orderType,
				ChannelLevel1Id: 1,
				Lid:             cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ChannelSummaryByLevel2AndDayResp{} }
		}, framework.WithSortFunc(sortChannelByLevel2AndDay))
}

// ====== 渠道接口 - OrderType 变体 ======

// TestSummaryByLevel1WithOrderTypeAll 测试一级渠道统计 - OrderType=0(主订单)
func TestSummaryByLevel1WithOrderTypeAll(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByLevel1/OrderType0", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ChannelSummaryByLevel1Req{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit:     10,
				OrderType: common.OrderType(0),
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ChannelSummaryByLevel1Resp{} }
		}, framework.WithSortFunc(sortChannelByLevel1))
}

// TestSummaryByLevel1WithOrderTypeAllOrders 测试一级渠道统计 - OrderType=2(全部订单)
func TestSummaryByLevel1WithOrderTypeAllOrders(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByLevel1/OrderType2", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ChannelSummaryByLevel1Req{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit:     10,
				OrderType: common.OrderType(2),
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ChannelSummaryByLevel1Resp{} }
		}, framework.WithSortFunc(sortChannelByLevel1))
}

// ====== 渠道接口 - ExcludeLid 实际值（排除过滤） ======

// TestSummaryByLevel1WithExcludeLid 测试一级渠道统计 - 传入ExcludeLid排除指定产品
func TestSummaryByLevel1WithExcludeLid(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByLevel1/ExcludeLid", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.ChannelSummaryByLevel1Req{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Limit:      10,
				OrderType:  orderType,
				Lid:        cfg.Lid,
				ExcludeLid: cfg.ExcludeLid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.ChannelSummaryByLevel1Resp{} }
		}, framework.WithSortFunc(sortChannelByLevel1))
}
