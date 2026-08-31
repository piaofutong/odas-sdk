package basic_analyze_test

import (
	"testing"

	"github.com/piaofutong/odas-sdk/odas"
	basicAnalyzeV5 "github.com/piaofutong/odas-sdk/odas/basic_analyze"
	"github.com/piaofutong/odas-sdk/odas/common"
	"github.com/piaofutong/odas-sdk/test/config"
)

// ====== 订单接口 ======

// TestToiSummary 测试团散单汇总接口
func TestToiSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "ToiSummary", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.OrderToiSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Lid:       cfg.Lid,
				OrderType: orderType,
			}
			return req, func() interface{} { return &basicAnalyzeV5.OrderToiSummaryResp{} }
		})
}

// TestToiStatistics 测试团散单统计接口
func TestToiStatistics(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "ToiStatistics", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &basicAnalyzeV5.OrderToiStatisticsReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Lid: cfg.Lid,
			}
			return req, func() interface{} { return &basicAnalyzeV5.OrderToiStatisticsResp{} }
		})
}
