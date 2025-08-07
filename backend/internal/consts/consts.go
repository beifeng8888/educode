package consts

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

var (
	Namespace      = g.Cfg().MustGet(context.TODO(), "namespace").String()
	RequestPercent = g.Cfg().MustGet(context.TODO(), "requestPercent").Float64()
	AllowDomain    = func() []string {
		domains := g.Cfg().MustGet(context.TODO(), "cros.allowDomain").Slice()
		res := make([]string, len(domains))
		for idx, domain := range domains {
			res[idx] = domain.(string)
		}
		g.Log().Info(context.TODO(), "AllowDomains: ", res)
		return res
	}()
)

// metadata
const (
	UserId      = "educode/uid"
	Id          = "educode/id"
	Name        = "educode/name"
	CreateAt    = "educode/create_at"
	UpdateAt    = "educode/update_at"
	Description = "educode/description"
	App         = "app"
)

// Limits
const (
	LimitGb           = "educode/limitGb"
	ResourceCpuMilli  = "educode/resourceCpuMilli"
	ResourceMemoryMb  = "educode/resourceMemoryMb"
	ResourceStorageGb = "educode/resourceStorageGb"
)

// Workspace Status
const (
	WorkspaceStatusStopped    = 0
	WorkspaceStatusRunning    = 1
	WorkspaceStatusRestarting = 2
)
