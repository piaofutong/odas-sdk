package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/piaofutong/odas-sdk/odas/common"
)

// ServiceConfig 单个 ODAS 服务配置
type ServiceConfig struct {
	Name      string // 服务名称，如 "A" 或 "B"
	BaseURL   string // 服务地址
	AccessId  string // 应用 ID
	AccessKey string // 应用密钥
	Token     string // 认证令牌（为空时自动获取）
	Nonce     string // 随机字符串
}

// TestConfig 测试配置
type TestConfig struct {
	ServiceA ServiceConfig
	ServiceB ServiceConfig

	// 公共测试参数
	StartTime       time.Time
	EndTime         time.Time
	OrderType       common.OrderType
	Sid             []int64
	Gid             []int64
	Lid             []int64
	ExcludeLid      []int64
	TicketId        []int64
	Province        []string
	ChannelLevel1Id []int64
	ChannelLevel2Id []int64
}

// DefaultConfig 返回默认配置（从环境变量读取，未设置则使用默认值）
func DefaultConfig() *TestConfig {
	serviceConf := ServiceConfig{
		Name:      "A",
		BaseURL:   envOr("ODAS_A_BASE_URL", "http://192.168.222.222:50052"),
		AccessId:  envOr("ODAS_A_ACCESS_ID", "abcdefg"),
		AccessKey: envOr("ODAS_A_ACCESS_KEY", "abcdefg"),
		Nonce:     envOr("ODAS_A_NONCE", "123456789"),
	}

	// serviceConf := ServiceConfig{
	// 	Name:      "A",
	// 	BaseURL:   envOr("ODAS_A_BASE_URL", "https://odas.12301.cc"),
	// 	AccessId:  envOr("ODAS_A_ACCESS_ID", "jHBJIqmJTRQyZZMM8kw9Bm4TITjckkip"),
	// 	AccessKey: envOr("ODAS_A_ACCESS_KEY", "AQ30nUlxdr6h5LVhsJ78FRUKMCNQiAMI"),
	// 	Nonce:     envOr("ODAS_A_NONCE", "123456789"),
	// }
	cfg := &TestConfig{
		ServiceA:        serviceConf,
		ServiceB:        serviceConf,
		Sid:             parseInt64Slice(envOr("ODAS_SID", ""), []int64{}),
		Gid:             []int64{168, 169, 170, 171, 172},
		Lid:             parseInt64Slice(envOr("ODAS_LID", ""), []int64{}),
		ExcludeLid:      parseInt64Slice(envOr("ODAS_EXCLUDE_LID", ""), []int64{}),
		TicketId:        parseInt64Slice(envOr("ODAS_TICKET_ID", ""), []int64{}),
		Province:        parseStringSlice(envOr("ODAS_PROVINCE", "福建省"), []string{"福建省"}),
		ChannelLevel1Id: parseInt64Slice(envOr("ODAS_CHANNEL_LEVEL1_ID", "1"), []int64{1}),
		ChannelLevel2Id: parseInt64Slice(envOr("ODAS_CHANNEL_LEVEL2_ID", ""), []int64{}),
		OrderType:       common.OrderType(0),
	}
	return cfg
}

func envOr(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

// parseInt64Slice 将逗号分隔的字符串解析为 []int64，空字符串返回 defaultVal
func parseInt64Slice(s string, defaultVal []int64) []int64 {
	if s == "" {
		return defaultVal
	}
	parts := strings.Split(s, ",")
	result := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if v, err := strconv.ParseInt(p, 10, 64); err == nil {
			result = append(result, v)
		}
	}
	if len(result) == 0 {
		return defaultVal
	}
	return result
}

// parseStringSlice 将逗号分隔的字符串解析为 []string，空字符串返回 defaultVal
func parseStringSlice(s string, defaultVal []string) []string {
	if s == "" {
		return defaultVal
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	if len(result) == 0 {
		return defaultVal
	}
	return result
}
