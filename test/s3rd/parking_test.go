package s3rd

import (
	"testing"
	"time"

	"github.com/piaofutong/odas-sdk/odas"
	s3rdV5 "github.com/piaofutong/odas-sdk/odas/s3rd"
	"github.com/piaofutong/odas-sdk/test/config"
	"github.com/piaofutong/odas-sdk/test/framework"
)

// TestInoutSummaryByHour 测试按小时出入场数据接口
func TestInoutSummaryByHour(t *testing.T) {
	now := time.Now()
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name: "InoutSummaryByHour",
		Request: &s3rdV5.ParkingInoutSummaryByHourReq{
			Sid:     cfg.Sid,
			Date:    now,
			Compare: now.AddDate(0, 0, -1),
		},
		NewResp: func() interface{} { return &s3rdV5.ParkingInoutSummaryByHourResp{} },
	})
}

// TestLocationInSummary 测试按地区维度入场数据接口（多时间范围）
func TestLocationInSummary(t *testing.T) {
	dualIAM.RunDualCompareWithTimeSpans(t, "LocationInSummary", config.TimeRangeScenarios(),
		func(ts config.TimeSpanScenario) (odas.IRequest, func() interface{}) {
			req := &s3rdV5.ParkingLocationInSummaryReq{
				Sid:      cfg.Sid,
				Start:    ts.Start,
				End:      ts.End,
				Province: "福建省",
				Unknown:  true,
				Limit:    10,
			}
			return req, func() interface{} { return &s3rdV5.ParkingLocationInSummaryResp{} }
		})
}

// TestSpace 测试停车位信息查询接口
func TestSpace(t *testing.T) {
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name: "Space",
		Request: &s3rdV5.ParkingSpaceReq{
			Sid: cfg.Sid,
		},
		NewResp: func() interface{} { return &s3rdV5.ParkingSpaceResp{} },
	})
}
