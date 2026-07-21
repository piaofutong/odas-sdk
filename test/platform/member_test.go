package platform_test

import (
	"os"
	"testing"

	platformV5 "github.com/piaofutong/odas-sdk/odas/platform"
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

// TestMemberGetSubMemberBySid 测试按sid查询子会员接口
func TestMemberGetSubMemberBySid(t *testing.T) {
	var sid int64
	if len(cfg.Sid) > 0 {
		sid = cfg.Sid[0]
	}
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name: "MemberGetSubMemberBySid",
		Request: &platformV5.MemberGetSubMemberBySidReq{
			Sid: sid,
		},
		NewResp: func() interface{} { return &platformV5.MemberGetSubMemberBySidResp{} },
	})
}
