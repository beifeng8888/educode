package k8s

import (
	"context"
	"educode/internal/consts"
	"strconv"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (s *sK8s) CreateSvc(ctx context.Context, workspaceId uint64) error {
	svcClient := s.clientset.CoreV1().Services(consts.Namespace)
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      Id2workspaceName(workspaceId),
			Namespace: consts.Namespace,
		},
		Spec: corev1.ServiceSpec{
			ClusterIP: "None",
			Selector: map[string]string{
				consts.Id: strconv.Itoa(int(workspaceId)),
			},
		},
	}
	_, err := svcClient.Create(ctx, service, metav1.CreateOptions{})
	return err
}

func (s *sK8s) DeleteSvc(ctx context.Context, id uint64) error {
	svcClient := s.clientset.CoreV1().Services(consts.Namespace)
	return svcClient.Delete(ctx, Id2workspaceName(id), metav1.DeleteOptions{})
}
