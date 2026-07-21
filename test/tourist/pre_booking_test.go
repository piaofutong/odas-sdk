package tourist_test

import (
	"sort"
	"testing"

	"github.com/piaofutong/odas-sdk/odas"
	"github.com/piaofutong/odas-sdk/odas/common"
	touristV5 "github.com/piaofutong/odas-sdk/odas/tourist"
	"github.com/piaofutong/odas-sdk/test/config"
	"github.com/piaofutong/odas-sdk/test/framework"
)

// ====== 排序辅助函数 ======

// sortPreBookingByProvinceDate 对按日期省份预购分布响应先按 Ymd 再按 Province 升序排序
func sortPreBookingByProvinceDate(resp interface{}) {
	r := resp.(*touristV5.PreBookingTouristSummaryByProvinceAndDateResp)
	sort.Slice(r.List, func(i, j int) bool {
		if r.List[i].Ymd != r.List[j].Ymd {
			return r.List[i].Ymd < r.List[j].Ymd
		}
		return r.List[i].Province < r.List[j].Province
	})
}

// ====== 预约接口 ======

// TestPreBookingSummary 测试提前预订汇总接口（多时间范围）
func TestPreBookingSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "PreBookingSummary", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PreBookingSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Lid:        cfg.Lid,
				ExcludeLid: cfg.ExcludeLid,
				OrderType:  cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PreBookingSummaryResp{} }
		})
}

// TestSummaryByType 测试按预购时长分组统计接口（多时间范围）
func TestSummaryByType(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SummaryByType", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PreBookingSummaryByTypeReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Lid:        cfg.Lid,
				ExcludeLid: cfg.ExcludeLid,
				OrderType:  cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PreBookingSummaryByTypeResp{} }
		})
}

// TestPreBookingTouristSexSummaryByAgeAndDate 测试按日期+年龄段预购性别分布接口（多时间范围）
func TestPreBookingTouristSexSummaryByAgeAndDate(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "PreBookingTouristSexSummaryByAgeAndDate", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PreBookingTouristSexSummaryByAgeAndDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType: cfg.OrderType,
				TicketId:  cfg.TicketId,
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.PreBookingTouristSexSummaryByAgeAndDateResp{} }
		})
}

// TestPreBookingTouristSummaryByCountryProvinceAndDate 测试按日期+国家省份预购分布接口（多时间范围）
func TestPreBookingTouristSummaryByCountryProvinceAndDate(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "PreBookingTouristSummaryByCountryProvinceAndDate", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PreBookingTouristSummaryByCountryProvinceAndDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:     cfg.OrderType,
				DimensionType: 1,
				Limit:         10,
				Lid:           cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.PreBookingTouristSummaryByCountryProvinceAndDateResp{} }
		})
}

// TestPreBookingTouristSummaryByProvinceAndDate 测试按日期+省份预购分布接口（多时间范围）
func TestPreBookingTouristSummaryByProvinceAndDate(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "PreBookingTouristSummaryByProvinceAndDate", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PreBookingTouristSummaryByProvinceAndDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:     cfg.OrderType,
				DimensionType: 1,
				Limit:         10,
				Lid:           cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.PreBookingTouristSummaryByProvinceAndDateResp{} }
		}, framework.WithSortFunc(sortPreBookingByProvinceDate))
}

// ====== 预约接口 - DimensionType=2（验证维度）变体 ======

// TestPreBookingTouristSummaryByCountryProvinceAndDateWithVerifyDimension 测试按日期+国家省份预购分布 - DimensionType=2（验证维度）
func TestPreBookingTouristSummaryByCountryProvinceAndDateWithVerifyDimension(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "PreBookingTouristSummaryByCountryProvinceAndDate/VerifyDimension", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PreBookingTouristSummaryByCountryProvinceAndDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:     cfg.OrderType,
				DimensionType: 2,
				Limit:         10,
				Lid:           cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.PreBookingTouristSummaryByCountryProvinceAndDateResp{} }
		})
}

// TestPreBookingTouristSummaryByProvinceAndDateWithVerifyDimension 测试按日期+省份预购分布 - DimensionType=2（验证维度）
func TestPreBookingTouristSummaryByProvinceAndDateWithVerifyDimension(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "PreBookingTouristSummaryByProvinceAndDate/VerifyDimension", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PreBookingTouristSummaryByProvinceAndDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:     cfg.OrderType,
				DimensionType: 2,
				Limit:         10,
				Lid:           cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.PreBookingTouristSummaryByProvinceAndDateResp{} }
		}, framework.WithSortFunc(sortPreBookingByProvinceDate))
}

// ====== 预约接口 - ExcludeLid 实际值（排除过滤） ======

// TestPreBookingSummaryWithExcludeLid 测试提前预订汇总 - 传入ExcludeLid排除指定产品
func TestPreBookingSummaryWithExcludeLid(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "PreBookingSummary/ExcludeLid", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PreBookingSummaryReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Lid:        cfg.Lid,
				ExcludeLid: cfg.ExcludeLid,
				OrderType:  cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PreBookingSummaryResp{} }
		})
}

// ====== 预约接口 - TicketId 实际值 ======

// TestPreBookingTouristSexSummaryByAgeAndDateWithTicketId 测试按日期+年龄段预购性别分布 - 传入TicketId筛选
func TestPreBookingTouristSexSummaryByAgeAndDateWithTicketId(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "PreBookingTouristSexSummaryByAgeAndDate/WithTicketId", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PreBookingTouristSexSummaryByAgeAndDateReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType: cfg.OrderType,
				TicketId:  cfg.TicketId,
				Lid:       cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.PreBookingTouristSexSummaryByAgeAndDateResp{} }
		})
}
