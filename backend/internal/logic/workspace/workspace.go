package workspace

import (
	"educode/internal/infra/k8s"
	"educode/internal/infra/tmpl"
	"educode/internal/model/entity"
	"educode/internal/service"
)

type sWorkspace struct {
	engine   tmpl.IEngine
	deployer k8s.IDeployer
}

func init() {
	service.RegisterWorkspace(&sWorkspace{
		engine:   tmpl.NewEngine(),
		deployer: k8s.NewDeployer(),
	})
}

type workspaceDetails struct {
	entity.Workspaces
	Username        string `json:"username"`
	TemplateName    string `json:"templateName"`
	TemplateVersion string `json:"templateVersion"`
	NamespaceName   string `json:"namespaceName"`
}
