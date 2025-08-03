package k8s

import (
	"context"
	"educode/internal/model/entity"
	"flag"
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

type IK8s interface {
	// pvc
	GetPvcList(ctx context.Context, uid uint64) ([]entity.Pvcs, error)
	GetPvc(ctx context.Context, id uint64) (*entity.Pvcs, error)
	CreatePvc(ctx context.Context, pvc *entity.Pvcs) error
	DeletePvc(ctx context.Context, id uint64) error
	// workspace
	GetWorkspaceList(ctx context.Context, uid uint64) ([]entity.Workspaces, error)
	GetWorkspace(ctx context.Context, id uint64) (*entity.Workspaces, error)
	CreateWorkspace(ctx context.Context, workspace *entity.Workspaces, mounts []entity.WorkspacePvcMounts) error
	DeleteWorkspace(ctx context.Context, id uint64) error
	// mount
	GetWorkspaceMount(ctx context.Context, id uint64) ([]entity.WorkspacePvcMounts, error)
	// svc
	CreateSvc(ctx context.Context, workspaceId uint64) error
	DeleteSvc(ctx context.Context, workspaceId uint64) error
}

var ins IK8s

func Register(i IK8s) {
	ins = i
}

func Get() IK8s {
	if ins == nil {
		panic("k8s dao not registered!")
	}
	return ins
}

type sK8s struct {
	clientset *kubernetes.Clientset
}

func New() *sK8s {
	clientset, err := newClient()
	if err != nil {
		panic(err.Error())
	}
	return &sK8s{
		clientset: clientset,
	}
}

func newClient() (*kubernetes.Clientset, error) {
	// Try to load in-cluster config
	config, err := rest.InClusterConfig()
	if err == nil {
		client, err := kubernetes.NewForConfig(config)
		if err == nil {
			return client, nil
		}
		err = nil
	}

	var kubeconfig *string
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "config"), "(optional) absolute path to the kubeconfig file")
	} else {
		kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
	}
	flag.Parse()

	// use the current context in kubeconfig
	config, err = clientcmd.BuildConfigFromFlags("", *kubeconfig)
	if err != nil {
		return nil, err
	}
	return kubernetes.NewForConfig(config)
}
