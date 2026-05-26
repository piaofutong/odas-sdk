package tourist_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/piaofutong/odas-sdk/odas"
	"github.com/piaofutong/odas-sdk/odas/auth"
	"github.com/piaofutong/odas-sdk/odas/common"
	types "github.com/piaofutong/odas-sdk/odas/common"
	touristV5 "github.com/piaofutong/odas-sdk/odas/tourist"
	"github.com/piaofutong/odas-sdk/test/utils"
	idsssdk "gitlab.12301.test/gopkg/idss-go-sdk"
	idsscommon "gitlab.12301.test/gopkg/idss-go-sdk/pb"
	"gitlab.12301.test/gopkg/idss-go-sdk/pb/tourist"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// 测试配置变量
var (
	// accessId   = "abcdefg"
	// accessKey  = "abcdefg"
	// token      = "558c0eba2e29b81091c159e7cbf931f6c22cc8db"
	accessId   = "srBrvFmatdEdUfzp"
	accessKey  = "iZcaaRcqKivPYdZaMbhnLCqvukcddHDg"
	token      = ""
	startTime  = time.Now().AddDate(0, -1, 0)
	endTime    = time.Now()
	sid        = []int64{3385}
	lid        = []int64{116157, 116155}
	excludeLid = []int64{116157, 116156}
	timeType   = int64(0)
	orderType  = common.OrderType(0)
)

// gRPC 客户端连接变量
var (
	ctx                  context.Context
	idssConn             *grpc.ClientConn
	flowConn             tourist.FlowServiceClient
	portraitConn         tourist.PortraitServiceClient
	preBookingConn       tourist.PreBookingServiceClient
	temporaryBookingConn tourist.TemporaryBookingServiceClient
)

// TestMain 设置测试环境
func TestMain(m *testing.M) {
	var err error
	// 设置本地模式，用于测试
	// odas.SetLocalMode()
	idssConn, err = idsssdk.NewClient(
		context.Background(),
		// "odas.12301.cc",
		// accessId,
		// accessKey,
		"127.0.0.1:50052",
		"rklXMeLpnwK2fz1B",
		"Oyr4nbXc67TYFZ8VISLfHsK9JCjgRiDM",
	)

	if err != nil {
		fmt.Printf("NewIDSSClient err: %v", err)
		os.Exit(-1)
	}

	ctx = context.Background()
	flowConn = tourist.NewFlowServiceClient(idssConn)
	portraitConn = tourist.NewPortraitServiceClient(idssConn)
	preBookingConn = tourist.NewPreBookingServiceClient(idssConn)
	temporaryBookingConn = tourist.NewTemporaryBookingServiceClient(idssConn)

	// getToken 获取有效的 token
	iam := odas.NewIAM(accessId, accessKey)

	// 获取新 token
	req := auth.NewTokenRequest(accessId, accessKey)
	var resp auth.TokenResponse
	if err := iam.Do(req, &resp); err != nil {
		fmt.Printf("GetToken err: %v", err)
		os.Exit(-1)
	}

	token = resp.AccessToken

	os.Exit(m.Run())
}

// // TestForecastTouristSummary 测试预测游客汇总接口
// func TestForecastTouristSummary(t *testing.T) {
// 	iam := odas.NewIAM(accessId, accessKey)
// 	req := &touristV5.ForecastTouristSummaryReq{
// 		Request: &common.PassedTimeSpanRequest{
// 			Start: startTime,
// 			End:   endTime,
// 			Type:  0,
// 			Sid:   sid,
// 		},
// 		OrderType:  0,
// 		Lid:        lid,
// 		ExcludeLid: excludeLid,
// 	}
// 	grpcReq := &tourist.ForecastTouristSummaryRequest{
// 		Request: &idsscommon.PassedTimeSpanRequest{
// 			Sid:      sid,
// 			Start:    timestamppb.New(startTime),
// 			End:      timestamppb.New(endTime),
// 			DateType: idsscommon.DateType_DAILY,
// 		},
// 		OrderType:  idsscommon.OrderType_MAIN,
// 		Lid:        lid,
// 		ExcludeLid: excludeLid,
// 	}

// 	// converter := utils.NewStructConverter()
// 	// converter.ConvertStruct(req, grpcReq)
// 	// // 直接比较两个请求结构体
// 	// utils.CompareResponses(t, &req, grpcReq, "ForecastTouristSummaryReq")

// 	// API 调用
// 	var apiResp touristV5.ForecastTouristSummaryResp
// 	err := iam.Do(req, &apiResp, odas.WithToken(token))
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	// gRPC 调用
// 	grpcResp, err := flowConn.ForecastTouristSummary(ctx, grpcReq)
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	if len(grpcResp.List) == 0 {
// 		t.Fatalf("测试失败，数据返回为空")
// 	}

// 	// 直接比较两个响应结构体
// 	utils.CompareResponses(t, &apiResp, grpcResp, "ForecastTouristSummary")

// 	t.Logf("响应 List: ListCount=%d", len(apiResp.List))
// }

// TestInsideAndOutsideByProvince 测试省内外游客接口
// func TestInsideAndOutsideByProvince(t *testing.T) {
// 	iam := odas.NewIAM(accessId, accessKey)
// 	req := &touristV5.InsideAndOutsideByProvinceReq{
// 		Request: &common.PassedTimeSpanRequest{
// 			Start: startTime,
// 			End:   endTime,
// 			Type:  timeType,
// 			Sid:   sid,
// 		},
// 		DimensionType: 1,
// 		Province:      "福建省",
// 		OrderType:     orderType,
// 	}
// 	grpcReq := &tourist.InsideAndOutsideByProvinceRequest{
// 		Request: &idsscommon.PassedTimeSpanRequest{
// 			Sid:      sid,
// 			Start:    timestamppb.New(startTime),
// 			End:      timestamppb.New(endTime),
// 			DateType: idsscommon.DateType_DAILY,
// 		},
// 		OrderType:     idsscommon.OrderType_MAIN,
// 		DimensionType: 1,
// 		Province:      "福建省",
// 	}

// 	// API 调用
// 	var apiResp touristV5.InsideAndOutsideByProvinceResp
// 	err := iam.Do(req, &apiResp, odas.WithToken(token))
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	// gRPC 调用
// 	grpcResp, err := portraitConn.InsideAndOutsideByProvince(ctx, grpcReq)
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	if len(grpcResp.Inside) == 0 {
// 		t.Fatalf("测试失败，数据返回为空")
// 	}

// 	if len(grpcResp.Outside) == 0 {
// 		t.Fatalf("测试失败，数据返回为空")
// 	}

// 	// 直接比较两个响应结构体
// 	utils.CompareResponses(t, &apiResp, grpcResp, "InsideAndOutsideByProvince")

// 	t.Logf("省内外游客统计结果: Total=%+v, InsideCount=%d, OutsideCount=%d", apiResp.Total, len(apiResp.Inside), len(apiResp.Outside))
// }

// // TestLastDayTemporaryBookingSummary 测试昨日临时预约汇总接口
// func TestLastDayTemporaryBookingSummary(t *testing.T) {
// 	iam := odas.NewIAM(accessId, accessKey)
// 	req := &touristV5.TemporaryBookingSummaryReq{
// 		Sid: sid[0],
// 	}
// 	grpcReq := &tourist.TemporaryBookingSummaryRequest{
// 		Sid: sid[0],
// 	}

// 	// API 调用
// 	var apiResp touristV5.TemporaryBookingSummaryResp
// 	err := iam.Do(req, &apiResp, odas.WithToken(token))
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	// gRPC 调用
// 	grpcResp, err := temporaryBookingConn.LastDayTemporaryBookingSummary(ctx, grpcReq)
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	if len(grpcResp.List) == 0 {
// 		t.Fatalf("测试失败，数据返回为空")
// 	}

// 	// 直接比较两个响应结构体
// 	utils.CompareResponses(t, &apiResp, grpcResp, "LastDayTemporaryBookingSummary")

// 	t.Logf("昨日临时预约统计结果: Total=%+v, ListCount=%d", apiResp.Total, len(apiResp.List))
// }

// TestPreBookingSummary 测试预约汇总接口
func TestPreBookingSummary(t *testing.T) {
	iam := odas.NewIAM(accessId, accessKey)
	req := &touristV5.PreBookingSummaryReq{
		Request: &common.PassedTimeSpanRequest{
			Start: startTime,
			End:   endTime,
			Type:  timeType,
			Sid:   sid,
		},
		Lid:       lid,
		OrderType: orderType,
	}
	grpcReq := &tourist.PreBookingServiceSummaryRequest{
		Request: &idsscommon.PassedTimeSpanRequest{
			Sid:      sid,
			Start:    timestamppb.New(startTime),
			End:      timestamppb.New(endTime),
			DateType: idsscommon.DateType_DAILY,
		},
		Lid:       lid,
		OrderType: idsscommon.OrderType_MAIN,
	}

	// API 调用
	var apiResp touristV5.PreBookingSummaryResp
	err := iam.Do(req, &apiResp, odas.WithToken(token))
	if err != nil {
		t.Fatal(err)
	}

	// gRPC 调用
	grpcResp, err := preBookingConn.Summary(ctx, grpcReq)
	if err != nil {
		t.Fatal(err)
	}

	if len(grpcResp.List) == 0 {
		t.Fatalf("测试失败，数据返回为空")
	}

	// 直接比较两个响应结构体
	utils.CompareResponses(t, &apiResp, grpcResp, "PreBookingSummary")

	t.Logf("预订汇总结果: Total=%+v, ListCount=%d", apiResp.Total, len(apiResp.List))
}

// TestSexSummaryByAge 测试年龄性别汇总接口
func TestSexSummaryByAge(t *testing.T) {
	iam := odas.NewIAM(accessId, accessKey)
	req := &touristV5.PortraitSexSummaryByAgeReq{
		Request: &common.PassedTimeSpanRequest{
			Start: startTime,
			End:   endTime,
			Type:  timeType,
			Sid:   sid,
		},
		DimensionType: 1,
		Lid:           lid,
		ExcludeLid:    excludeLid,
		OrderType:     orderType,
	}
	grpcReq := &tourist.SexSummaryByAgeRequest{
		Request: &idsscommon.PassedTimeSpanRequest{
			Sid:      sid,
			Start:    timestamppb.New(startTime),
			End:      timestamppb.New(endTime),
			DateType: idsscommon.DateType_DAILY,
		},
		Lid:           lid,
		ExcludeLid:    excludeLid,
		DimensionType: 1,
	}

	// API 调用
	var apiResp touristV5.PortraitSexSummaryByAgeResp
	err := iam.Do(req, &apiResp, odas.WithToken(token))
	if err != nil {
		t.Fatal(err)
	}

	// gRPC 调用
	grpcResp, err := portraitConn.SexSummaryByAge(ctx, grpcReq)
	if err != nil {
		t.Fatal(err)
	}

	if len(grpcResp.List) == 0 {
		t.Fatalf("测试失败，数据返回为空")
	}

	// 直接比较两个响应结构体
	utils.CompareResponses(t, &apiResp, grpcResp, "SexSummaryByAge")

	t.Logf("按年龄性别统计结果: Total=%+v, ListCount=%d", apiResp.Total, len(apiResp.List))
}

// TestSummaryByType 测试按类型统计接口
func TestSummaryByType(t *testing.T) {
	iam := odas.NewIAM(accessId, accessKey)
	req := &touristV5.PreBookingSummaryByTypeReq{
		Request: &common.PassedTimeSpanRequest{
			Start: startTime,
			End:   endTime,
			Type:  timeType,
			Sid:   sid,
		},
		Lid:        lid,
		ExcludeLid: excludeLid,
		OrderType:  orderType,
	}
	grpcReq := &tourist.SummaryByTypeRequest{
		Request: &idsscommon.PassedTimeSpanRequest{
			Sid:      sid,
			Start:    timestamppb.New(startTime),
			End:      timestamppb.New(endTime),
			DateType: idsscommon.DateType_DAILY,
		},
		OrderType:  idsscommon.OrderType_MAIN,
		Lid:        lid,
		ExcludeLid: excludeLid,
	}

	// API 调用
	var apiResp touristV5.PreBookingSummaryByTypeResp
	err := iam.Do(req, &apiResp, odas.WithToken(token))
	if err != nil {
		t.Fatal(err)
	}

	// gRPC 调用
	grpcResp, err := preBookingConn.SummaryByType(ctx, grpcReq)
	if err != nil {
		t.Fatal(err)
	}

	if len(grpcResp.List) == 0 {
		t.Fatalf("测试失败，数据返回为空")
	}

	// 直接比较两个响应结构体
	utils.CompareResponses(t, &apiResp, grpcResp, "SummaryByType")

	t.Logf("按类型统计结果: Total=%+v, ListCount=%d", apiResp.Total, len(apiResp.List))
}

// TestTicketSummaryByPayChannel 测试按支付渠道统计门票分布接口
func TestTicketSummaryByPayChannel(t *testing.T) {
	iam := odas.NewIAM(accessId, accessKey)
	req := &touristV5.PortraitTicketSummaryByPayChannelReq{
		Request: &common.PassedTimeSpanRequest{
			Start: startTime,
			End:   endTime,
			Type:  timeType,
			Sid:   sid,
		},
		Lid:        lid,
		ExcludeLid: excludeLid,
		OrderType:  orderType,
	}
	grpcReq := &tourist.TicketSummaryByPayChannelRequest{
		Request: &idsscommon.PassedTimeSpanRequest{
			Sid:      sid,
			Start:    timestamppb.New(startTime),
			End:      timestamppb.New(endTime),
			DateType: idsscommon.DateType_DAILY,
		},
		OrderType:  idsscommon.OrderType_MAIN,
		Lid:        lid,
		ExcludeLid: excludeLid,
	}

	// API 调用
	var apiResp touristV5.PortraitTicketSummaryByPayChannelResp
	err := iam.Do(req, &apiResp, odas.WithToken(token))
	if err != nil {
		t.Fatal(err)
	}

	// gRPC 调用
	grpcResp, err := portraitConn.TicketSummaryByPayChannel(ctx, grpcReq)
	if err != nil {
		t.Fatal(err)
	}

	if len(grpcResp.List) == 0 {
		t.Fatalf("测试失败，数据返回为空")
	}

	// 直接比较两个响应结构体
	utils.CompareResponses(t, &apiResp, grpcResp, "TicketSummaryByPayChannel")

	t.Logf("按支付渠道统计门票分布结果: ListCount=%d", len(apiResp.List))
}

// TestTouristLocalByTicket 测试按门票统计本地游客接口
// func TestTouristLocalByTicket(t *testing.T) {
// 	iam := odas.NewIAM(accessId, accessKey)
// 	req := &touristV5.TouristSummaryByLocalReq{
// 		Request: &common.PassedTimeSpanRequest{
// 			Sid:   sid,
// 			Start: startTime,
// 			End:   endTime,
// 			Type:  timeType,
// 		},
// 		RegionType: 1,
// 		Lid:        lid,
// 		ExcludeLid: excludeLid,
// 		OrderType:  orderType,
// 		// Province:   "福建省",
// 		// City:       "厦门市",
// 		Limit:   10,
// 		Unknown: true,
// 	}
// 	grpcReq := &tourist.TouristSummaryByLocalRequest{
// 		Request: &idsscommon.PassedTimeSpanRequest{
// 			Sid:      sid,
// 			Start:    timestamppb.New(startTime),
// 			End:      timestamppb.New(endTime),
// 			DateType: idsscommon.DateType_DAILY,
// 		},
// 		RegionType: 1,
// 		Lid:        lid,
// 		ExcludeLid: excludeLid,
// 		OrderType:  idsscommon.OrderType_MAIN,
// 		// Province:   "福建省",
// 		// City:       "厦门市",
// 		Limit:   10,
// 		Unknown: true,
// 	}

// 	// API 调用
// 	var apiResp touristV5.TouristSummaryByLocalResp
// 	err := iam.Do(req, &apiResp, odas.WithToken(token))
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	// gRPC 调用
// 	grpcResp, err := portraitConn.TouristLocalByTicket(ctx, grpcReq)
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	if len(grpcResp.List) == 0 {
// 		t.Fatalf("测试失败，数据返回为空")
// 	}

// 	// 直接比较两个响应结构体
// 	utils.CompareResponses(t, &apiResp, grpcResp, "TouristSummaryByLocal")

// 	t.Logf("按门票统计本地游客结果: ListCount=%d", len(apiResp.List))
// }

// // TestTouristSummary 测试游客统计接口
// func TestTouristSummary(t *testing.T) {
// 	iam := odas.NewIAM(accessId, accessKey)
// 	req := &touristV5.TouristSummaryReq{
// 		Request: &common.PassedTimeSpanRequest{
// 			Start: startTime,
// 			End:   endTime,
// 			Type:  timeType,
// 			Sid:   sid,
// 		},
// 		OrderType: orderType,
// 	}
// 	grpcReq := &tourist.TouristSummaryRequest{
// 		Request: &idsscommon.PassedTimeSpanRequest{
// 			Sid:      sid,
// 			Start:    timestamppb.New(startTime),
// 			End:      timestamppb.New(endTime),
// 			DateType: idsscommon.DateType_DAILY,
// 		},
// 		OrderType: idsscommon.OrderType_MAIN,
// 	}

// 	// API 调用
// 	var apiResp touristV5.TouristSummaryResp
// 	err := iam.Do(req, &apiResp, odas.WithToken(token))
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	// gRPC 调用
// 	grpcResp, err := flowConn.TouristSummary(ctx, grpcReq)
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	if len(grpcResp.List) == 0 {
// 		t.Fatalf("测试失败，数据返回为空")
// 	}

// 	// 直接比较两个响应结构体
// 	utils.CompareResponses(t, &apiResp, grpcResp, "TouristSummary")

// 	t.Logf("游客统计结果: ListCount=%d", len(apiResp.List))
// }

// TestTouristSummaryByCity 测试按城市统计游客分布接口
func TestTouristSummaryByCity(t *testing.T) {
	iam := odas.NewIAM(accessId, accessKey)
	req := &touristV5.PortraitTouristSummaryByCityReq{
		Request: &common.PassedTimeSpanRequest{
			Start: startTime,
			End:   endTime,
			Type:  timeType,
			Sid:   sid,
		},
		OrderType:     types.OrderType(orderType),
		DimensionType: 1,
		Province:      "福建省",
		Limit:         10,
		Lid:           lid,
		ExcludeLid:    excludeLid,
	}
	grpcReq := &tourist.TouristSummaryByCityRequest{
		Request: &idsscommon.PassedTimeSpanRequest{
			Sid:      sid,
			Start:    timestamppb.New(startTime),
			End:      timestamppb.New(endTime),
			DateType: idsscommon.DateType_DAILY,
		},
		Lid:           lid,
		ExcludeLid:    excludeLid,
		OrderType:     idsscommon.OrderType_MAIN,
		DimensionType: 1,
		Province:      "福建省",
		Limit:         10,
	}

	// API 调用
	var apiResp touristV5.PortraitTouristSummaryByCityResp
	err := iam.Do(req, &apiResp, odas.WithToken(token))
	if err != nil {
		t.Fatal(err)
	}

	// gRPC 调用
	grpcResp, err := portraitConn.TouristSummaryByCity(ctx, grpcReq)
	if err != nil {
		t.Fatal(err)
	}

	if len(grpcResp.List) == 0 {
		t.Fatalf("测试失败，数据返回为空")
	}

	// 直接比较两个响应结构体
	utils.CompareResponses(t, &apiResp, grpcResp, "TouristSummaryByCity")

	t.Logf("按城市统计游客分布结果: Total=%+v, ListCount=%d", apiResp.Total, len(apiResp.List))
}

// TestTouristSummaryByDistrict 测试按区县统计游客分布接口
func TestTouristSummaryByDistrict(t *testing.T) {
	iam := odas.NewIAM(accessId, accessKey)
	req := &touristV5.PortraitTouristSummaryByDistrictReq{
		Request: &common.PassedTimeSpanRequest{
			Start: startTime,
			End:   endTime,
			Type:  timeType,
			Sid:   sid,
		},
		OrderType:     types.OrderType(orderType),
		DimensionType: 1,
		// Province:      "福建省",
		// City:          "厦门市",
		Limit:      10,
		Lid:        lid,
		ExcludeLid: excludeLid,
	}
	grpcReq := &tourist.TouristSummaryByDistrictRequest{
		Request: &idsscommon.PassedTimeSpanRequest{
			Sid:      sid,
			Start:    timestamppb.New(startTime),
			End:      timestamppb.New(endTime),
			DateType: idsscommon.DateType_DAILY,
		},
		Lid:           lid,
		ExcludeLid:    excludeLid,
		OrderType:     idsscommon.OrderType_MAIN,
		DimensionType: 1,
		// Province:      "福建省",
		// City:          "厦门市",
		Limit: 10,
	}

	// API 调用
	var apiResp touristV5.PortraitTouristSummaryByDistrictResp
	err := iam.Do(req, &apiResp, odas.WithToken(token))
	if err != nil {
		t.Fatal(err)
	}

	// gRPC 调用
	grpcResp, err := portraitConn.TouristSummaryByDistrict(ctx, grpcReq)
	if err != nil {
		t.Fatal(err)
	}

	if len(grpcResp.List) == 0 {
		t.Fatalf("测试失败，数据返回为空")
	}

	// 直接比较两个响应结构体
	utils.CompareResponses(t, &apiResp, grpcResp, "TouristSummaryByDistrict")

	t.Logf("按区县统计游客分布结果: Total=%+v, ListCount=%d", apiResp.Total, len(apiResp.List))
}

// TestTouristSummaryByPeer 测试按同行人数统计游客分布接口
func TestTouristSummaryByPeer(t *testing.T) {
	iam := odas.NewIAM(accessId, accessKey)
	req := &touristV5.PortraitTouristSummaryByPeerReq{
		Request: &common.PassedTimeSpanRequest{
			Start: startTime,
			End:   endTime,
			Type:  timeType,
			Sid:   sid,
		},
		Province:   "福建省",
		Lid:        lid,
		ExcludeLid: excludeLid,
		OrderType:  orderType,
	}
	grpcReq := &tourist.TouristSummaryByPeerRequest{
		Request: &idsscommon.PassedTimeSpanRequest{
			Sid:      sid,
			Start:    timestamppb.New(startTime),
			End:      timestamppb.New(endTime),
			DateType: idsscommon.DateType_DAILY,
		},
		Lid:        lid,
		ExcludeLid: excludeLid,
		Province:   "福建省",
		OrderType:  idsscommon.OrderType_MAIN,
	}

	// API 调用
	var apiResp touristV5.PortraitTouristSummaryByPeerResp
	err := iam.Do(req, &apiResp, odas.WithToken(token))
	if err != nil {
		t.Fatal(err)
	}

	// gRPC 调用
	grpcResp, err := portraitConn.TouristSummaryByPeer(ctx, grpcReq)
	if err != nil {
		t.Fatal(err)
	}

	if len(grpcResp.List) == 0 {
		t.Fatalf("测试失败，数据返回为空")
	}

	// 直接比较两个响应结构体
	utils.CompareResponses(t, &apiResp, grpcResp, "TouristSummaryByPeer")

	t.Logf("按同行人数统计游客分布结果: Total=%+v, ListCount=%d", apiResp.Total, len(apiResp.List))
}

// TestTouristSummaryByProvince 测试按省份统计游客分布接口
func TestTouristSummaryByProvince(t *testing.T) {
	iam := odas.NewIAM(accessId, accessKey)
	req := &touristV5.PortraitTouristSummaryByProvinceReq{
		Request: &common.PassedTimeSpanRequest{
			Start: startTime,
			End:   endTime,
			Type:  timeType, Sid: sid,
		},
		DimensionType: 1,
		Limit:         10,
		Lid:           lid,
		ExcludeLid:    excludeLid,
		OrderType:     orderType,
	}
	grpcReq := &tourist.TouristSummaryByProvinceRequest{
		Request: &idsscommon.PassedTimeSpanRequest{
			Sid:      sid,
			Start:    timestamppb.New(startTime),
			End:      timestamppb.New(endTime),
			DateType: idsscommon.DateType_DAILY,
		},
		OrderType:     idsscommon.OrderType_MAIN,
		Lid:           lid,
		ExcludeLid:    excludeLid,
		DimensionType: 1,
		Limit:         10,
	}

	// API 调用
	var apiResp touristV5.PortraitTouristSummaryByProvinceResp
	err := iam.Do(req, &apiResp, odas.WithToken(token))
	if err != nil {
		t.Fatal(err)
	}

	// gRPC 调用
	grpcResp, err := portraitConn.TouristSummaryByProvince(ctx, grpcReq)
	if err != nil {
		t.Fatal(err)
	}

	if len(grpcResp.List) == 0 {
		t.Fatalf("测试失败，数据返回为空")
	}

	// 直接比较两个响应结构体
	utils.CompareResponses(t, &apiResp, grpcResp, "TouristSummaryByProvince")

	t.Logf("按省份统计游客分布结果: Total=%+v, ListCount=%d", apiResp.Total, len(apiResp.List))
}
