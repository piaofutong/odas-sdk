package s3rd

import (
	"testing"

	"github.com/piaofutong/odas-sdk/odas"
	s3rdV5 "github.com/piaofutong/odas-sdk/odas/s3rd"
	"github.com/piaofutong/odas-sdk/test/config"
)

// TestOccupancy 测试酒店入住率接口（多时间范围）
func TestOccupancy(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "Occupancy", config.TimeRangeScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &s3rdV5.LvyunHotelOccupancyReq{
				Sid:   cfg.Sid,
				Start: ts.Start,
				End:   ts.End,
			}
			return req, func() interface{} { return &s3rdV5.LvyunHotelOccupancyResp{} }
		})
}

// TestRevenueSummaryByCodeCategory 测试按代码分类收入汇总接口（多时间范围）
func TestRevenueSummaryByCodeCategory(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "RevenueSummaryByCodeCategory", config.TimeRangeScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &s3rdV5.LvyunHotelRevenueSummaryByCodeCategoryReq{
				Sid:          cfg.Sid,
				Start:        ts.Start,
				End:          ts.End,
				CodeCategory: []string{"A", "C", "M", "O", "G", "T", "R", "L"},
			}
			return req, func() interface{} { return &s3rdV5.LvyunHotelRevenueSummaryByCodeCategoryResp{} }
		})
}

// TestRmOrderSummary 测试客房订单汇总接口（多时间范围）
func TestRmOrderSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "RmOrderSummary", config.TimeRangeScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &s3rdV5.LvyunHotelRmOrderSummaryReq{
				Sid:   cfg.Sid,
				Start: ts.Start,
				End:   ts.End,
			}
			return req, func() interface{} { return &s3rdV5.LvyunHotelRmOrderSummaryResp{} }
		})
}

// TestRmSaleSummary 测试客房销售汇总接口（多时间范围）
func TestRmSaleSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "RmSaleSummary", config.TimeRangeScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &s3rdV5.LvyunHotelRmSaleSummaryReq{
				Sid:   cfg.Sid,
				Start: ts.Start,
				End:   ts.End,
			}
			return req, func() interface{} { return &s3rdV5.LvyunHotelRmSaleSummaryResp{} }
		})
}

// TestRmSaleSummaryByBind 测试按绑定关系客房销售汇总接口（多时间范围）
func TestRmSaleSummaryByBind(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "RmSaleSummaryByBind", config.TimeRangeScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &s3rdV5.LvyunHotelRmSaleSummaryByBindReq{
				Sid:   cfg.Sid,
				Start: ts.Start,
				End:   ts.End,
			}
			return req, func() interface{} { return &s3rdV5.LvyunHotelRmSaleSummaryByBindResp{} }
		})
}
