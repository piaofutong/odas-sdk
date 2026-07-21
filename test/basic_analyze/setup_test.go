package basic_analyze_test

import (
	"os"
	"testing"

	"github.com/piaofutong/odas-sdk/odas/common"
	"github.com/piaofutong/odas-sdk/test/config"
	"github.com/piaofutong/odas-sdk/test/framework"
)

var (
	dualIAM   *framework.DualIAM
	cfg       *config.TestConfig
	orderType = common.OrderType(1) // basic_analyze 默认使用子订单类型
)

func TestMain(m *testing.M) {
	cfg = config.DefaultConfig()
	dualIAM = framework.NewDualIAM(cfg)
	os.Exit(m.Run())
}
