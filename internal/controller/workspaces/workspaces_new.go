package workspaces

import (
	"educode/api/workspaces"
	workspacesservice "educode/internal/service/workspaces"
)

var (
	s = workspacesservice.New()
)

type ControllerV1 struct{}

func NewV1() workspaces.IWorkspacesV1 {
	return &ControllerV1{}
}
