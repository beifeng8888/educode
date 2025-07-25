package k8s

import (
	"context"
	"educode/internal/model/entity"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

type IK8s interface {
	GetPvcList(ctx context.Context, uid uint64) ([]entity.Pvcs, error)
	GetPvc(ctx context.Context, id uint64) (*entity.Pvcs, error)
	CreatePvc(ctx context.Context, pvcs *entity.Pvcs) error
	DeletePvc(ctx context.Context, id uint64) error
}

var ins IK8s

func Register(i IK8s) {
	ins = i
}

func Get() IK8s {
	if ins == nil {
		panic("k8s service not registered!")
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
	if err != nil {
		return nil, err
	}

	return kubernetes.NewForConfig(config)
}
