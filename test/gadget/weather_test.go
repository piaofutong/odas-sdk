package gadget_test

import (
	"os"
	"testing"

	"github.com/piaofutong/odas-sdk/odas/gadget"
	"github.com/piaofutong/odas-sdk/test/config"
	"github.com/piaofutong/odas-sdk/test/framework"
)

var (
	dualIAM *framework.DualIAM
	cfg     *config.TestConfig
)

func TestMain(m *testing.M) {
	cfg = config.DefaultConfig()
	dualIAM = framework.NewDualIAM(cfg)
	os.Exit(m.Run())
}

// TestWeather 测试天气查询接口（基本天气）
func TestWeather(t *testing.T) {
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name:    "Weather",
		Request: gadget.NewWeather("101230201"), // 福建武夷山天气编码
		NewResp: func() interface{} { return &gadget.WeatherResponse{} },
	})
}

// TestWeatherWithForecast 测试天气查询接口（含预报）
func TestWeatherWithForecast(t *testing.T) {
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name:    "WeatherWithForecast",
		Request: gadget.NewWeather("101230201", gadget.WithEnableForecast()),
		NewResp: func() interface{} { return &gadget.WeatherResponse{} },
	})
}

// TestWeatherWithAQI 测试天气查询接口（含空气质量）
func TestWeatherWithAQI(t *testing.T) {
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name:    "WeatherWithAQI",
		Request: gadget.NewWeather("101230201", gadget.WithEnableAQI()),
		NewResp: func() interface{} { return &gadget.WeatherResponse{} },
	})
}
