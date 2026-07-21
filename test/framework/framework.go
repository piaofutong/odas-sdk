package framework

import (
	"fmt"
	"log"
	"reflect"
	"testing"

	"github.com/piaofutong/odas-sdk/odas"
	"github.com/piaofutong/odas-sdk/odas/auth"
	"github.com/piaofutong/odas-sdk/test/config"
	"github.com/piaofutong/odas-sdk/test/utils"
)

// SortFunc 对响应结果进行排序，消除因数据库排序不确定导致的比对差异
type SortFunc func(interface{})

// DualIAM 封装 A/B 两个 ODAS 服务客户端
type DualIAM struct {
	A      *odas.IAM
	B      *odas.IAM
	TokenA string
	TokenB string
}

// NewDualIAM 根据配置创建双服务客户端
func NewDualIAM(cfg *config.TestConfig) *DualIAM {
	iamA := odas.NewIAM(cfg.ServiceA.AccessId, cfg.ServiceA.AccessKey, odas.WithIAMBaseURL(cfg.ServiceA.BaseURL))
	iamB := odas.NewIAM(cfg.ServiceB.AccessId, cfg.ServiceB.AccessKey, odas.WithIAMBaseURL(cfg.ServiceB.BaseURL))

	// 自动获取 Token
	tokenA := cfg.ServiceA.Token
	if tokenA == "" {
		tokenA = fetchToken(iamA, cfg.ServiceA.AccessId, cfg.ServiceA.AccessKey)
	}
	tokenB := cfg.ServiceB.Token
	if tokenB == "" {
		tokenB = fetchToken(iamB, cfg.ServiceB.AccessId, cfg.ServiceB.AccessKey)
	}

	return &DualIAM{
		A:      iamA,
		B:      iamB,
		TokenA: tokenA,
		TokenB: tokenB,
	}
}

// fetchToken 从服务获取认证令牌
func fetchToken(iam *odas.IAM, accessId, accessKey string) string {
	req := auth.NewTokenRequest(accessId, accessKey)
	var resp auth.TokenResponse
	if err := iam.Do(req, &resp); err != nil {
		panic(fmt.Sprintf("获取Token失败: %v", err))
	}
	return resp.AccessToken
}

// TestCase 定义一个可复用的测试用例
type TestCase struct {
	Name     string            // 测试名
	Request  odas.IRequest      // ODAS 请求（A/B 共用同一个请求对象）
	NewResp  func() interface{} // 响应工厂函数，每次创建新实例
	SortFunc SortFunc           // 可选：在对比前对响应进行排序，消除数据库排序不确定性
}

// RunDualCompare 执行 A/B 对比测试（单次请求）
func (d *DualIAM) RunDualCompare(t *testing.T, tc TestCase) {
	t.Helper()

	// 调用服务A
	respA := tc.NewResp()
	if err := d.A.Do(tc.Request, respA, odas.WithToken(d.TokenA)); err != nil {
		t.Fatalf("A服务调用失败: %v", err)
	}

	// 调用服务B
	respB := tc.NewResp()
	if err := d.B.Do(tc.Request, respB, odas.WithToken(d.TokenB)); err != nil {
		t.Fatalf("B服务调用失败: %v", err)
	}

	// 对比前先排序，消除数据库排序不确定性
	if tc.SortFunc != nil {
		tc.SortFunc(respA)
		tc.SortFunc(respB)
	}

	// 检查空响应并输出警告
	if isEmptyResponse(respA) {
		log.Printf("[WARN] %s: A服务返回空响应", tc.Name)
	}
	if isEmptyResponse(respB) {
		log.Printf("[WARN] %s: B服务返回空响应", tc.Name)
	}

	// 比较两个同类型响应
	utils.CompareResponses(t, respA, respB, tc.Name)
}

// isEmptyResponse 检查响应是否为空（零值）
func isEmptyResponse(resp interface{}) bool {
	if resp == nil {
		return true
	}
	v := reflect.ValueOf(resp)
	// 解引用指针
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}
	return v.IsZero()
}

// TimeSpanOption 时间跨度测试选项
type TimeSpanOption struct {
	filterDateType *int64  // 只运行特定 dateType 的场景
	sortFunc       SortFunc // 可选：在对比前对响应进行排序，消除数据库排序不确定性
}

// WithFilterDateType 设置只运行特定 dateType 的场景
func WithFilterDateType(dateType int64) func(*TimeSpanOption) {
	return func(o *TimeSpanOption) {
		o.filterDateType = &dateType
	}
}

// WithSortFunc 设置在对比前对响应进行排序，消除数据库排序不确定性
func WithSortFunc(fn SortFunc) func(*TimeSpanOption) {
	return func(o *TimeSpanOption) {
		o.sortFunc = fn
	}
}

// RunDualCompareWithTimeSpans 对所有时间跨度场景执行 A/B 对比
// buildReq: 根据时间跨度场景构建请求和响应工厂函数
func (d *DualIAM) RunDualCompareWithTimeSpans(
	t *testing.T,
	testName string,
	scenarios []config.TimeSpanGenerator,
	buildReq func(scenario config.TimeSpanScenario) (odas.IRequest, func() interface{}),
	opts ...func(*TimeSpanOption),
) {
	t.Helper()

	var options TimeSpanOption
	for _, opt := range opts {
		opt(&options)
	}

	for _, gen := range scenarios {
		scenario := gen()

		// 如果配置了只运行特定 dateType，跳过不匹配的
		if options.filterDateType != nil && scenario.DateType != *options.filterDateType {
			continue
		}

		t.Run(scenario.Name, func(t *testing.T) {
			req, newResp := buildReq(scenario)
			d.RunDualCompare(t, TestCase{
				Name:     testName + "/" + scenario.Name,
				Request:  req,
				NewResp:  newResp,
				SortFunc: options.sortFunc,
			})
		})
	}
}
