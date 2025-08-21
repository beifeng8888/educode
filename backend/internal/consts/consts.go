package consts

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

var (
	Namespace   = g.Cfg().MustGet(context.TODO(), "kubernetes.namespace").String()
	AllowDomain = func() []string {
		domains := g.Cfg().MustGet(context.TODO(), "cros.allowDomain").Slice()
		res := make([]string, len(domains))
		for idx, domain := range domains {
			res[idx] = domain.(string)
		}
		g.Log().Info(context.TODO(), "AllowDomains: ", res)
		return res
	}()
)

type Keys string

const (
	KeyUserID = Keys("userID")
)

const (
	WorkspaceStatusPending  = "PENDING"
	WorkspaceStatusApplying = "APPLYING"
	WorkspaceStatusRunning  = "RUNNING"
	WorkspaceStatusStopped  = "STOPPED"
	WorkspaceStatusDegraded = "DEGRADED"
	WorkspaceStatusFailed   = "FAILED"
	WorkspaceStatusDeleting = "DELETING"
	WorkspaceStatusDeleted  = "DELETED"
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
