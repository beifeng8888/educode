package consts

const (
	Namespace = "educode"
)

// metadata
const (
	UserId      = "educode/uid"
	Id          = "educode/id"
	Name        = "educode/name"
	CreateAt    = "educode/create_at"
	UpdateAt    = "educode/update_at"
	Description = "educode/description"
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
