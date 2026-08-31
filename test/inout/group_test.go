package inout_test

import (
	"testing"

	"github.com/piaofutong/odas-sdk/odas"
	"github.com/piaofutong/odas-sdk/odas/common"
	inoutV5 "github.com/piaofutong/odas-sdk/odas/inout"
	"github.com/piaofutong/odas-sdk/test/framework"
)

// TestGroupList 测试统计组列表接口
func TestGroupList(t *testing.T) {
	var sid int64
	if len(cfg.Sid) > 0 {
		sid = cfg.Sid[0]
	}
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name: "GroupList",
		Request: &inoutV5.GroupGroupListReq{
			Sid:   sid,
			Owner: false,
			Page: &common.Page{
				Page:     1,
				PageSize: 10,
			},
		},
		NewResp: func() interface{} { return &inoutV5.GroupGroupListResp{} },
	})
}

// TestGroupGet 测试获取统计组详情接口
// 注意：需要有效的统计组ID，可以先通过 TestGroupList 获取
func TestGroupGet(t *testing.T) {
	var sid int64
	if len(cfg.Sid) > 0 {
		sid = cfg.Sid[0]
	}

	// 先获取列表拿到一个有效的 group id
	var listResp inoutV5.GroupGroupListResp
	listReq := &inoutV5.GroupGroupListReq{
		Sid:   sid,
		Owner: false,
		Page: &common.Page{
			Page:     1,
			PageSize: 1,
		},
	}
	if err := dualIAM.A.Do(listReq, &listResp, odas.WithToken(dualIAM.TokenA)); err != nil {
		t.Fatalf("获取统计组列表失败: %v", err)
	}
	if len(listResp.List) == 0 {
		t.Skip("无可用的统计组，跳过 GroupGet 测试")
	}

	groupID := listResp.List[0].Id
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name: "GroupGet",
		Request: &inoutV5.GroupGroupGetReq{
			Id:  groupID,
			Sid: sid,
		},
		NewResp: func() interface{} { return &inoutV5.GroupGroupGetResp{} },
	})
}

// ====== 分组接口 - Owner=true 变体 ======

// TestGroupListWithOwner 测试统计组列表 - Owner=true（只返回自己创建的统计组）
func TestGroupListWithOwner(t *testing.T) {
	var sid int64
	if len(cfg.Sid) > 0 {
		sid = cfg.Sid[0]
	}
	dualIAM.RunDualCompare(t, framework.TestCase{
		Name: "GroupList/Owner",
		Request: &inoutV5.GroupGroupListReq{
			Sid:   sid,
			Owner: true,
			Page: &common.Page{
				Page:     1,
				PageSize: 10,
			},
		},
		NewResp: func() interface{} { return &inoutV5.GroupGroupListResp{} },
	})
}
