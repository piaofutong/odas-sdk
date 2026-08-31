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

// sortTouristByCity 对按城市游客分布响应按 City 升序排序
func sortTouristByCity(resp interface{}) {
	r := resp.(*touristV5.PortraitTouristSummaryByCityResp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].City < r.List[j].City })
}

// sortTouristByCountryProvince 对按国家省份游客分布响应先按 Country 再按 Province 升序排序
func sortTouristByCountryProvince(resp interface{}) {
	r := resp.(*touristV5.PortraitTouristSummaryByCountryAndProvinceResp)
	sort.Slice(r.List, func(i, j int) bool {
		if r.List[i].Country != r.List[j].Country {
			return r.List[i].Country < r.List[j].Country
		}
		return r.List[i].Province < r.List[j].Province
	})
}

// sortTouristByDistrict 对按区县游客分布响应按 District 升序排序
func sortTouristByDistrict(resp interface{}) {
	r := resp.(*touristV5.PortraitTouristSummaryByDistrictResp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].District < r.List[j].District })
}

// sortInsideAndOutsideByProvince 对省内外游客来源响应排序：Outside 按 Province，Inside 按 City
func sortInsideAndOutsideByProvince(resp interface{}) {
	r := resp.(*touristV5.PortraitInsideAndOutsideByProvinceResp)
	sort.Slice(r.Outside, func(i, j int) bool { return r.Outside[i].Province < r.Outside[j].Province })
	sort.Slice(r.Inside, func(i, j int) bool { return r.Inside[i].City < r.Inside[j].City })
}

// sortTouristByProvince 对按省份游客分布响应按 Province 升序排序
func sortTouristByProvince(resp interface{}) {
	r := resp.(*touristV5.PortraitTouristSummaryByProvinceResp)
	sort.Slice(r.List, func(i, j int) bool { return r.List[i].Province < r.List[j].Province })
}

// ====== 画像接口 ======

// TestSexSummaryByAge 测试按年龄段统计性别分布接口（多时间范围）
func TestSexSummaryByAge(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SexSummaryByAge", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitSexSummaryByAgeReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType: 1,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
				OrderType:     cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PortraitSexSummaryByAgeResp{} }
		})
}

// TestTicketSummaryByPayChannel 测试按支付渠道统计门票分布接口（多时间范围）
func TestTicketSummaryByPayChannel(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TicketSummaryByPayChannel", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTicketSummaryByPayChannelReq{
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
			return req, func() interface{} { return &touristV5.PortraitTicketSummaryByPayChannelResp{} }
		})
}

// TestTouristSummaryByCity 测试按城市统计游客分布接口（多时间范围）
func TestTouristSummaryByCity(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByCity", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByCityReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:     cfg.OrderType,
				DimensionType: 1,
				Province:      "福建省",
				Limit:         10,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByCityResp{} }
		}, framework.WithSortFunc(sortTouristByCity))
}

// TestTouristSummaryByCountryAndProvince 测试按国家+省份统计游客分布接口（多时间范围）
func TestTouristSummaryByCountryAndProvince(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByCountryAndProvince", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByCountryAndProvinceReq{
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
				Province:      "福建省",
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByCountryAndProvinceResp{} }
		}, framework.WithSortFunc(sortTouristByCountryProvince))
}

// TestTouristSummaryByDistrict 测试按区县统计游客分布接口（多时间范围）
func TestTouristSummaryByDistrict(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByDistrict", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByDistrictReq{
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
				ExcludeLid:    cfg.ExcludeLid,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByDistrictResp{} }
		}, framework.WithSortFunc(sortTouristByDistrict))
}

// TestInsideAndOutsideByProvince 测试省内外游客来源统计接口（多时间范围）
func TestInsideAndOutsideByProvince(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "InsideAndOutsideByProvince", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitInsideAndOutsideByProvinceReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Province:      "福建省",
				DimensionType: 1,
				Limit:         10,
				Unknown:       true,
				OrderType:     cfg.OrderType,
				Lid:           cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.PortraitInsideAndOutsideByProvinceResp{} }
		}, framework.WithSortFunc(sortInsideAndOutsideByProvince))
}

// TestTouristSummaryByPeer 测试按同行人数统计游客分布接口（多时间范围）
func TestTouristSummaryByPeer(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByPeer", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByPeerReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Province:   "福建省",
				Lid:        cfg.Lid,
				ExcludeLid: cfg.ExcludeLid,
				OrderType:  cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByPeerResp{} }
		})
}

// TestTouristSummaryByProvince 测试按省份统计游客分布接口（多时间范围）
func TestTouristSummaryByProvince(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByProvince", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByProvinceReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType: 1,
				Limit:         10,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
				OrderType:     cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByProvinceResp{} }
		}, framework.WithSortFunc(sortTouristByProvince))
}

// ====== 画像接口 - DimensionType=2（验证维度）变体 ======

// TestSexSummaryByAgeWithVerifyDimension 测试按年龄段统计性别分布 - DimensionType=2（验证维度）
// 注意：渠道筛选(ChannelLevel)仅支持预订维度(DimensionType=1)，核销维度下不能传ChannelLevel参数
func TestSexSummaryByAgeWithVerifyDimension(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SexSummaryByAge/VerifyDimension", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitSexSummaryByAgeReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType: 2,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
				OrderType:     cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PortraitSexSummaryByAgeResp{} }
		})
}

// TestTouristSummaryByCityWithVerifyDimension 测试按城市统计游客分布 - DimensionType=2（验证维度）
// 注意：渠道筛选(ChannelLevel)仅支持预订维度(DimensionType=1)，核销维度下不能传ChannelLevel参数
func TestTouristSummaryByCityWithVerifyDimension(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByCity/VerifyDimension", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByCityReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:    cfg.OrderType,
				DimensionType: 2,
				Province:     "福建省",
				Limit:        10,
				Lid:          cfg.Lid,
				ExcludeLid:   cfg.ExcludeLid,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByCityResp{} }
		}, framework.WithSortFunc(sortTouristByCity))
}

// TestTouristSummaryByCountryAndProvinceWithVerifyDimension 测试按国家+省份统计游客分布 - DimensionType=2（验证维度）
func TestTouristSummaryByCountryAndProvinceWithVerifyDimension(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByCountryAndProvince/VerifyDimension", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByCountryAndProvinceReq{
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
				Province:      "福建省",
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByCountryAndProvinceResp{} }
		}, framework.WithSortFunc(sortTouristByCountryProvince))
}

// TestTouristSummaryByDistrictWithVerifyDimension 测试按区县统计游客分布 - DimensionType=2（验证维度）
// 注意：渠道筛选(ChannelLevel)仅支持预订维度(DimensionType=1)，核销维度下不能传ChannelLevel参数
func TestTouristSummaryByDistrictWithVerifyDimension(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByDistrict/VerifyDimension", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByDistrictReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:    cfg.OrderType,
				DimensionType: 2,
				Limit:        10,
				Lid:          cfg.Lid,
				ExcludeLid:   cfg.ExcludeLid,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByDistrictResp{} }
		}, framework.WithSortFunc(sortTouristByDistrict))
}

// TestInsideAndOutsideByProvinceWithVerifyDimension 测试省内外游客来源统计 - DimensionType=2（验证维度）
// 注意：渠道筛选(ChannelLevel)仅支持预订维度(DimensionType=1)，核销维度下不能传ChannelLevel参数
func TestInsideAndOutsideByProvinceWithVerifyDimension(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "InsideAndOutsideByProvince/VerifyDimension", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitInsideAndOutsideByProvinceReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Province:     "福建省",
				DimensionType: 2,
				Limit:        10,
				Unknown:      true,
				OrderType:    cfg.OrderType,
				Lid:          cfg.Lid,
			}
			return req, func() interface{} { return &touristV5.PortraitInsideAndOutsideByProvinceResp{} }
		}, framework.WithSortFunc(sortInsideAndOutsideByProvince))
}

// TestTouristSummaryByProvinceWithVerifyDimension 测试按省份统计游客分布 - DimensionType=2（验证维度）
// 注意：渠道筛选(ChannelLevel)仅支持预订维度(DimensionType=1)，核销维度下不能传ChannelLevel参数
func TestTouristSummaryByProvinceWithVerifyDimension(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByProvince/VerifyDimension", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByProvinceReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType: 2,
				Limit:         10,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
				OrderType:     cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByProvinceResp{} }
		}, framework.WithSortFunc(sortTouristByProvince))
}

// ====== 画像接口 - ChannelLevel1Id / ChannelLevel2Id 渠道筛选（DimensionType=1 预订维度） ======

// TestSexSummaryByAgeWithChannelFilter 测试按年龄段统计性别分布 - 一级渠道筛选
func TestSexSummaryByAgeWithChannelFilter(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SexSummaryByAge/ChannelFilter", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitSexSummaryByAgeReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType:   1,
				Lid:             cfg.Lid,
				ExcludeLid:      cfg.ExcludeLid,
				OrderType:       cfg.OrderType,
				ChannelLevel1Id: cfg.ChannelLevel1Id,
			}
			return req, func() interface{} { return &touristV5.PortraitSexSummaryByAgeResp{} }
		})
}

// TestTouristSummaryByCityWithChannelFilter 测试按城市统计游客分布 - 渠道筛选
func TestTouristSummaryByCityWithChannelFilter(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByCity/ChannelFilter", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByCityReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:       cfg.OrderType,
				DimensionType:   1,
				Province:        "福建省",
				Limit:           10,
				Lid:             cfg.Lid,
				ExcludeLid:      cfg.ExcludeLid,
				ChannelLevel1Id: cfg.ChannelLevel1Id,
				ChannelLevel2Id: cfg.ChannelLevel2Id,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByCityResp{} }
		}, framework.WithSortFunc(sortTouristByCity))
}

// TestTouristSummaryByDistrictWithChannelFilter 测试按区县统计游客分布 - 渠道筛选
func TestTouristSummaryByDistrictWithChannelFilter(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByDistrict/ChannelFilter", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByDistrictReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:       cfg.OrderType,
				DimensionType:   1,
				Limit:           10,
				Lid:             cfg.Lid,
				ExcludeLid:      cfg.ExcludeLid,
				ChannelLevel1Id: cfg.ChannelLevel1Id,
				ChannelLevel2Id: cfg.ChannelLevel2Id,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByDistrictResp{} }
		}, framework.WithSortFunc(sortTouristByDistrict))
}

// TestInsideAndOutsideByProvinceWithChannelFilter 测试省内外游客来源统计 - 渠道筛选
func TestInsideAndOutsideByProvinceWithChannelFilter(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "InsideAndOutsideByProvince/ChannelFilter", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitInsideAndOutsideByProvinceReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Province:        "福建省",
				DimensionType:   1,
				Limit:           10,
				Unknown:         true,
				OrderType:       cfg.OrderType,
				Lid:             cfg.Lid,
				ChannelLevel1Id: cfg.ChannelLevel1Id,
				ChannelLevel2Id: cfg.ChannelLevel2Id,
			}
			return req, func() interface{} { return &touristV5.PortraitInsideAndOutsideByProvinceResp{} }
		}, framework.WithSortFunc(sortInsideAndOutsideByProvince))
}

// TestTouristSummaryByPeerWithChannelFilter 测试按同行人数统计游客分布 - 渠道筛选
func TestTouristSummaryByPeerWithChannelFilter(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByPeer/ChannelFilter", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByPeerReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				Province:        "福建省",
				Lid:             cfg.Lid,
				ExcludeLid:      cfg.ExcludeLid,
				OrderType:       cfg.OrderType,
				ChannelLevel1Id: cfg.ChannelLevel1Id,
				ChannelLevel2Id: cfg.ChannelLevel2Id,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByPeerResp{} }
		})
}

// TestTouristSummaryByProvinceWithChannelFilter 测试按省份统计游客分布 - 渠道筛选
func TestTouristSummaryByProvinceWithChannelFilter(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByProvince/ChannelFilter", config.AllTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByProvinceReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType:   1,
				Limit:           10,
				Lid:             cfg.Lid,
				ExcludeLid:      cfg.ExcludeLid,
				OrderType:       cfg.OrderType,
				ChannelLevel1Id: cfg.ChannelLevel1Id,
				ChannelLevel2Id: cfg.ChannelLevel2Id,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByProvinceResp{} }
		}, framework.WithSortFunc(sortTouristByProvince))
}

// ====== 画像接口 - ExcludeLid 实际值（排除过滤） ======

// TestSexSummaryByAgeWithExcludeLid 测试年龄段性别分布 - 传入ExcludeLid排除指定产品
func TestSexSummaryByAgeWithExcludeLid(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SexSummaryByAge/ExcludeLid", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitSexSummaryByAgeReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType: 1,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
				OrderType:     cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PortraitSexSummaryByAgeResp{} }
		})
}

// ====== 画像接口 - Province 实际值变体 ======

// TestTouristSummaryByProvinceWithProvince 测试按省份游客统计 - 传入Province筛选
func TestTouristSummaryByProvinceWithProvince(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByProvince/WithProvince", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByProvinceReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType: 1,
				Limit:         10,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
				OrderType:     cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByProvinceResp{} }
		}, framework.WithSortFunc(sortTouristByProvince))
}

// TestTouristSummaryByCityWithProvince 测试按城市游客统计 - 传入Province筛选
func TestTouristSummaryByCityWithProvince(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByCity/WithProvince", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByCityReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				OrderType:     cfg.OrderType,
				DimensionType: 1,
				Province:      "福建省",
				Limit:         10,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByCityResp{} }
		}, framework.WithSortFunc(sortTouristByCity))
}

// TestSexSummaryByAgeWithProvince 测试年龄段性别分布 - 传入Province筛选
func TestSexSummaryByAgeWithProvince(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SexSummaryByAge/WithProvince", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitSexSummaryByAgeReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType: 1,
				Province:      cfg.Province,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
				OrderType:     cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PortraitSexSummaryByAgeResp{} }
		})
}

// ====== 画像接口 - DimensionType=2（验证维度）变体 ======

// TestSexSummaryByAgeWithDimensionType2 测试年龄段性别分布 - DimensionType=2(验证维度)
func TestSexSummaryByAgeWithDimensionType2(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "SexSummaryByAge/DimensionType2", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitSexSummaryByAgeReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType: 2,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
				OrderType:     cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PortraitSexSummaryByAgeResp{} }
		})
}

// TestTouristSummaryByProvinceWithDimensionType2 测试按省份游客统计 - DimensionType=2(验证维度)
func TestTouristSummaryByProvinceWithDimensionType2(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "TouristSummaryByProvince/DimensionType2", config.DailyTimeSpanScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &touristV5.PortraitTouristSummaryByProvinceReq{
				Request: &common.PassedTimeSpanRequest{
					Start: ts.Start,
					End:   ts.End,
					Type:  ts.DateType,
					Sid:   cfg.Sid,
				},
				DimensionType: 2,
				Limit:         10,
				Lid:           cfg.Lid,
				ExcludeLid:    cfg.ExcludeLid,
				OrderType:     cfg.OrderType,
			}
			return req, func() interface{} { return &touristV5.PortraitTouristSummaryByProvinceResp{} }
		}, framework.WithSortFunc(sortTouristByProvince))
}
