package tourist_test

import (
	"testing"

	"github.com/piaofutong/odas-sdk/odas"
	"github.com/piaofutong/odas-sdk/odas/common"
	touristV5 "github.com/piaofutong/odas-sdk/odas/tourist"
	"github.com/piaofutong/odas-sdk/test/config"
)

// ====== 客流接口 ======

// TestForecastTouristSummary 测试客流预测数据汇总接口（多时间范围）
func TestForecastTouristSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "ForecastTouristSummary", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.FlowForecastTouristSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Unknown:   true,
				OrderType: cfg.OrderType,
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.FlowForecastTouristSummaryResp{} }
		})
}

// TestFlowTouristSummary 测试客流统计数据汇总接口（多时间范围）
func TestFlowTouristSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "FlowTouristSummary", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.FlowTouristSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Unknown:       true,
				OrderType:     cfg.OrderType,
				DimensionType: 1,
				Lid:           cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.FlowTouristSummaryResp{} }
		})
}

// ====== 客流接口 - Unknown=false 变体 ======

// TestForecastTouristSummaryWithoutUnknown 测试客流预测数据汇总 - Unknown=false（不含未知类型数据）
func TestForecastTouristSummaryWithoutUnknown(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "ForecastTouristSummary/WithoutUnknown", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.FlowForecastTouristSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Unknown:   false,
				OrderType: cfg.OrderType,
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.FlowForecastTouristSummaryResp{} }
		})
}

// TestFlowTouristSummaryWithoutUnknown 测试客流统计数据汇总 - Unknown=false（不含未知类型数据）
func TestFlowTouristSummaryWithoutUnknown(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "FlowTouristSummary/WithoutUnknown", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.FlowTouristSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Unknown:       false,
				OrderType:     cfg.OrderType,
				DimensionType: 1,
				Lid:           cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.FlowTouristSummaryResp{} }
		})
}

// ====== 客流接口 - OrderType 变体 ======

// TestForecastTouristSummaryWithOrderType0 测试客流预测 - OrderType=0(主订单)
func TestForecastTouristSummaryWithOrderType0(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "ForecastTouristSummary/OrderType0", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.FlowForecastTouristSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Unknown:   true,
				OrderType: common.OrderType(0),
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.FlowForecastTouristSummaryResp{} }
		})
}

// TestForecastTouristSummaryWithOrderType2 测试客流预测 - OrderType=2(全部订单)
func TestForecastTouristSummaryWithOrderType2(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "ForecastTouristSummary/OrderType2", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.FlowForecastTouristSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Unknown:   true,
				OrderType: common.OrderType(2),
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.FlowForecastTouristSummaryResp{} }
		})
}

// TestFlowTouristSummaryWithOrderType0 测试客流统计 - OrderType=0(主订单)
func TestFlowTouristSummaryWithOrderType0(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "FlowTouristSummary/OrderType0", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.FlowTouristSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Unknown:       true,
				OrderType:     common.OrderType(0),
				DimensionType: 1,
				Lid:           cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.FlowTouristSummaryResp{} }
		})
}

// TestFlowTouristSummaryWithOrderType2 测试客流统计 - OrderType=2(全部订单)
func TestFlowTouristSummaryWithOrderType2(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "FlowTouristSummary/OrderType2", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.FlowTouristSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Unknown:       true,
				OrderType:     common.OrderType(2),
				DimensionType: 1,
				Lid:           cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.FlowTouristSummaryResp{} }
		})
}

// ====== 客流接口 - DimensionType=2（验证维度）变体 ======

// TestFlowTouristSummaryWithDimensionType2 测试客流统计 - DimensionType=2(验证维度)
func TestFlowTouristSummaryWithDimensionType2(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "FlowTouristSummary/DimensionType2", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.FlowTouristSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Unknown:       true,
				OrderType:     cfg.OrderType,
				DimensionType: 2,
				Lid:           cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.FlowTouristSummaryResp{} }
		})
}
