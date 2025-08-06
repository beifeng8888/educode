package k8s

import (
	"context"
	"educode/internal/consts"
	"educode/internal/model/entity"
	"strconv"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

func (s *sK8s) GetPvcList(ctx context.Context, uid string) ([]entity.Pvcs, error) {
	pvcClient := s.clientset.CoreV1().PersistentVolumeClaims(consts.Namespace)
	selector := labels.SelectorFromSet(labels.Set{
		consts.UserId: uid,
	})

	listOptions := metav1.ListOptions{
		LabelSelector: selector.String(),
	}

	list, err := pvcClient.List(ctx, listOptions)
	if err != nil {
		return nil, err
	}

	pvcs := make([]entity.Pvcs, 0)
	for _, x := range list.Items {
		id := x.ObjectMeta.Labels[consts.Id]
		userId := x.ObjectMeta.Labels[consts.UserId]
		pvcName := x.ObjectMeta.Annotations[consts.Name]
		limitGb, _ := strconv.Atoi(x.ObjectMeta.Annotations[consts.LimitGb])
		pvcs = append(pvcs, entity.Pvcs{
			Id:               id,
			UserId:           userId,
			PvcName:          pvcName,
			LimitGb:          uint(limitGb),
			StorageClassName: *x.Spec.StorageClassName,
			AccessMode:       string(x.Spec.AccessModes[0]),
			CreatedAt:        gtime.NewFromStr(x.Annotations[consts.CreateAt]),
			UpdatedAt:        gtime.NewFromStr(x.Annotations[consts.UpdateAt]),
			Status:           string(x.Status.Phase),
		})
	}

	return pvcs, nil
}

func (s *sK8s) GetPvc(ctx context.Context, id string) (*entity.Pvcs, error) {
	pvcClient := s.clientset.CoreV1().PersistentVolumeClaims(consts.Namespace)
	pvc, err := pvcClient.Get(ctx, id2pvcName(id), metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	userId := pvc.ObjectMeta.Labels[consts.UserId]
	pvcName := pvc.ObjectMeta.Annotations[consts.Name]
	limitGb, _ := strconv.Atoi(pvc.ObjectMeta.Annotations[consts.LimitGb])
	return &entity.Pvcs{
		Id:               id,
		UserId:           userId,
		PvcName:          pvcName,
		LimitGb:          uint(limitGb),
		StorageClassName: *pvc.Spec.StorageClassName,
		AccessMode:       string(pvc.Spec.AccessModes[0]),
		CreatedAt:        gtime.NewFromStr(pvc.Annotations[consts.CreateAt]),
		UpdatedAt:        gtime.NewFromStr(pvc.Annotations[consts.UpdateAt]),
		Status:           string(pvc.Status.Phase),
	}, nil
}

func (s *sK8s) CreatePvc(ctx context.Context, pvc *entity.Pvcs) error {
	pvcClient := s.clientset.CoreV1().PersistentVolumeClaims(consts.Namespace)
	p := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      id2pvcName(pvc.Id),
			Namespace: consts.Namespace,
			Labels: map[string]string{
				consts.Id:     pvc.Id,
				consts.UserId: pvc.UserId,
			},
			Annotations: map[string]string{
				consts.Name:     pvc.PvcName,
				consts.LimitGb:  strconv.Itoa(int(pvc.LimitGb)),
				consts.CreateAt: pvc.CreatedAt.String(),
				consts.UpdateAt: pvc.UpdatedAt.String(),
			},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.PersistentVolumeAccessMode(pvc.AccessMode)},
			StorageClassName: &pvc.StorageClassName,
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: resource.MustParse(strconv.Itoa(int(pvc.LimitGb)) + "Gi"),
				},
			},
		},
	}
	_, err := pvcClient.Create(ctx, p, metav1.CreateOptions{})
	return err
}

func (s *sK8s) DeletePvc(ctx context.Context, id string) error {
	pvcClient := s.clientset.CoreV1().PersistentVolumeClaims(consts.Namespace)
	return pvcClient.Delete(ctx, id2pvcName(id), metav1.DeleteOptions{})
}

func id2pvcName(id string) string {
	return "pvc-" + id
}

func pvcName2id(name string) (string, error) {
	if len(name) <= 4 || name[:4] != "pvc-" {
		return "", gerror.NewCode(gcode.CodeInternalError, "Unknowing pvc name")
	}
	return name[4:], nil
}
