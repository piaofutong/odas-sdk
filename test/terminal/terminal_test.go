package terminal

import (
	"os"
	"testing"

	terminalV5 "github.com/piaofutong/odas-sdk/odas/terminal"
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

// TestDevicesList 测试设备列表查询接口
func TestDevicesList(t *testing.T) {
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name: "DevicesList",
		Request: &terminalV5.DevicesListReq{
			Sid:        cfg.Sid,
			Page:       1,
			PageSize:   10,
			DeviceType: 1,
		},
		NewResp: func() interface{} { return &terminalV5.DevicesListResp{} },
	})
}
