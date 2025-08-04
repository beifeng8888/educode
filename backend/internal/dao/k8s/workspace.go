package k8s

import (
	"context"
	"educode/internal/consts"
	"educode/internal/dao"
	"educode/internal/model/entity"
	"strconv"

	"github.com/gogf/gf/v2/os/gtime"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

func (s *sK8s) GetWorkspaceList(ctx context.Context, uid uint64) ([]entity.Workspaces, error) {
	staClient := s.clientset.AppsV1().StatefulSets(consts.Namespace)
	selector := labels.SelectorFromSet(labels.Set{
		consts.UserId: strconv.Itoa(int(uid)),
	})
	staList, err := staClient.List(ctx, metav1.ListOptions{
		LabelSelector: selector.String(),
	})
	if err != nil {
		return nil, err
	}
	workspaces := make([]entity.Workspaces, 0)
	for _, sta := range staList.Items {
		id, err := strconv.Atoi(sta.ObjectMeta.Labels[consts.Id])
		if err != nil {
			return nil, err
		}
		resourceCpuMilli, err := strconv.Atoi(sta.ObjectMeta.Annotations[consts.ResourceCpuMilli])
		if err != nil {
			return nil, err
		}
		resourceMemoryMb, err := strconv.Atoi(sta.ObjectMeta.Annotations[consts.ResourceMemoryMb])
		if err != nil {
			return nil, err
		}
		resourceStorageGb, err := strconv.Atoi(sta.ObjectMeta.Annotations[consts.ResourceStorageGb])
		if err != nil {
			return nil, err
		}
		env, err := envVars2env(sta.Spec.Template.Spec.Containers[0].Env)
		if err != nil {
			return nil, err
		}
		workspaces = append(workspaces, entity.Workspaces{
			Id:                uint64(id),
			UserId:            uid,
			WorkspaceName:     sta.ObjectMeta.Labels[consts.Name],
			Image:             sta.Spec.Template.Spec.Containers[0].Image,
			ResourceCpuMilli:  uint(resourceCpuMilli),
			ResourceMemoryMb:  uint(resourceMemoryMb),
			ResourceStorageGb: uint(resourceStorageGb),
			Envs:              env,
			CreatedAt:         gtime.NewFromStr(sta.ObjectMeta.Annotations[consts.CreateAt]),
			UpdatedAt:         gtime.NewFromStr(sta.ObjectMeta.Annotations[consts.UpdateAt]),
			Description:       sta.ObjectMeta.Annotations[consts.Description],
		})
	}
	return workspaces, nil
}

func (s *sK8s) GetWorkspace(ctx context.Context, id uint64) (*entity.Workspaces, error) {
	staClient := s.clientset.AppsV1().StatefulSets(consts.Namespace)
	sta, err := staClient.Get(ctx, Id2workspaceName(id), metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	userId, err := strconv.Atoi(sta.ObjectMeta.Labels[consts.UserId])
	if err != nil {
		return nil, err
	}
	resourceCpuMilli, err := strconv.Atoi(sta.ObjectMeta.Annotations[consts.ResourceCpuMilli])
	if err != nil {
		return nil, err
	}
	resourceMemoryMb, err := strconv.Atoi(sta.ObjectMeta.Annotations[consts.ResourceMemoryMb])
	if err != nil {
		return nil, err
	}
	resourceStorageGb, err := strconv.Atoi(sta.ObjectMeta.Annotations[consts.ResourceStorageGb])
	if err != nil {
		return nil, err
	}
	env, err := envVars2env(sta.Spec.Template.Spec.Containers[0].Env)
	if err != nil {
		return nil, err
	}
	return &entity.Workspaces{
		Id:                id,
		UserId:            uint64(userId),
		WorkspaceName:     sta.ObjectMeta.Labels[consts.Name],
		Image:             sta.Spec.Template.Spec.Containers[0].Image,
		ResourceCpuMilli:  uint(resourceCpuMilli),
		ResourceMemoryMb:  uint(resourceMemoryMb),
		ResourceStorageGb: uint(resourceStorageGb),
		Envs:              env,
		CreatedAt:         gtime.NewFromStr(sta.ObjectMeta.Annotations[consts.CreateAt]),
		UpdatedAt:         gtime.NewFromStr(sta.ObjectMeta.Annotations[consts.UpdateAt]),
		Description:       sta.ObjectMeta.Annotations[consts.Description],
	}, nil
}

func (s *sK8s) CreateWorkspace(ctx context.Context, workspace *entity.Workspaces, mounts []entity.WorkspacePvcMounts) error {
	staClient := s.clientset.AppsV1().StatefulSets(consts.Namespace)

	volumes := make([]corev1.Volume, 0)
	volumesMounts := make([]corev1.VolumeMount, 0)
	for _, mount := range mounts {
		volumes = append(volumes, corev1.Volume{
			Name: id2mountName(mount.Id),
			VolumeSource: corev1.VolumeSource{
				PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
					ClaimName: id2pvcName(mount.PvcId),
				},
			},
		})
		volumesMounts = append(volumesMounts, corev1.VolumeMount{
			Name:      id2mountName(mount.Id),
			MountPath: mount.MountPath,
		})
	}

	env, err := env2envVars(workspace.Envs)
	if err != nil {
		return err
	}

	statefulSet := &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      Id2workspaceName(workspace.Id),
			Namespace: consts.Namespace,
			Labels: map[string]string{
				consts.Id:     strconv.Itoa(int(workspace.Id)),
				consts.UserId: strconv.Itoa(int(workspace.UserId)),
			},
			Annotations: map[string]string{
				consts.Name:              workspace.WorkspaceName,
				consts.ResourceCpuMilli:  strconv.Itoa(int(workspace.ResourceCpuMilli)),
				consts.ResourceMemoryMb:  strconv.Itoa(int(workspace.ResourceMemoryMb)),
				consts.ResourceStorageGb: strconv.Itoa(int(workspace.ResourceStorageGb)),
				consts.CreateAt:          workspace.CreatedAt.String(),
				consts.UpdateAt:          workspace.UpdatedAt.String(),
				consts.Description:       workspace.Description,
			},
		},
		Spec: appsv1.StatefulSetSpec{
			ServiceName: Id2workspaceName(workspace.Id),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					consts.Id: strconv.Itoa(int(workspace.Id)),
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						consts.Id: strconv.Itoa(int(workspace.Id)),
					},
				},
				Spec: corev1.PodSpec{
					Volumes: volumes,
					Containers: []corev1.Container{
						{
							Name:         Id2workspaceName(workspace.Id),
							Image:        workspace.Image,
							Env:          env,
							VolumeMounts: volumesMounts,
							Resources: corev1.ResourceRequirements{
								Limits: corev1.ResourceList{
									corev1.ResourceCPU:              resource.MustParse(strconv.Itoa(int(workspace.ResourceCpuMilli)) + "m"),
									corev1.ResourceMemory:           resource.MustParse(strconv.Itoa(int(workspace.ResourceMemoryMb)) + "Mi"),
									corev1.ResourceEphemeralStorage: resource.MustParse(strconv.Itoa(int(workspace.ResourceStorageGb)) + "Gi"),
								},
								Requests: corev1.ResourceList{
									corev1.ResourceCPU:              resource.MustParse(strconv.Itoa(int(float64(workspace.ResourceCpuMilli)*consts.RequestPercent)) + "m"),
									corev1.ResourceMemory:           resource.MustParse(strconv.Itoa(int(float64(workspace.ResourceMemoryMb)*consts.RequestPercent)) + "Mi"),
									corev1.ResourceEphemeralStorage: resource.MustParse(strconv.Itoa(int(float64(workspace.ResourceStorageGb)*consts.RequestPercent)) + "Gi"),
								},
							},
						},
					},
					AutomountServiceAccountToken: boolPoint(false),
				},
			},
		},
	}
	_, err = staClient.Create(ctx, statefulSet, metav1.CreateOptions{})

	return err
}

func (s *sK8s) DeleteWorkspace(ctx context.Context, id uint64) error {
	staClient := s.clientset.AppsV1().StatefulSets(consts.Namespace)
	return staClient.Delete(ctx, Id2workspaceName(id), metav1.DeleteOptions{})
}

func Id2workspaceName(id uint64) string {
	return "workspace-" + strconv.Itoa(int(id))
}

func env2envVars(env string) ([]corev1.EnvVar, error) {
	m, err := dao.Env2map(env)
	if err != nil {
		return nil, err
	}
	envVars := make([]corev1.EnvVar, 0)
	for key, val := range m {
		envVars = append(envVars, corev1.EnvVar{
			Name:  key,
			Value: val,
		})
	}
	return envVars, nil
}

func envVars2env(envVars []corev1.EnvVar) (string, error) {
	m := make(map[string]string)
	for _, kv := range envVars {
		m[kv.Name] = kv.Value
	}
	return dao.Map2env(m)
}

func boolPoint(b bool) *bool {
	return &b
}
