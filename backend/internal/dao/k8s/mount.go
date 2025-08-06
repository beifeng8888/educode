package k8s

import (
	"context"
	"educode/internal/consts"
	"educode/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (s *sK8s) GetWorkspaceMount(ctx context.Context, id string) ([]entity.WorkspacePvcMounts, error) {
	staClient := s.clientset.AppsV1().StatefulSets(consts.Namespace)
	sta, err := staClient.Get(ctx, Id2workspaceName(id), metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	volumes := sta.Spec.Template.Spec.Volumes
	mount2pvc := make(map[string]string)
	for _, volume := range volumes {
		mountId, err := mountName2id(volume.Name)
		if err != nil {
			return nil, err
		}
		pvcId, err := pvcName2id(volume.PersistentVolumeClaim.ClaimName)
		if err != nil {
			return nil, err
		}
		mount2pvc[mountId] = pvcId
	}

	res := make([]entity.WorkspacePvcMounts, 0)
	mounts := sta.Spec.Template.Spec.Containers[0].VolumeMounts
	for _, mount := range mounts {
		mountId, err := mountName2id(mount.Name)
		if err != nil {
			return nil, err
		}
		pvcId, ok := mount2pvc[mountId]
		if !ok {
			return nil, gerror.NewCode(gcode.CodeInternalError, "Unknowing mount: "+mount.Name)
		}
		res = append(res, entity.WorkspacePvcMounts{
			Id:          mountId,
			WorkspaceId: id,
			PvcId:       pvcId,
			MountPath:   mount.MountPath,
		})
	}

	return res, nil
}

func id2mountName(id string) string {
	return "mount-" + id
}

func mountName2id(name string) (string, error) {
	if len(name) <= 6 || name[:6] != "mount-" {
		return "", gerror.NewCode(gcode.CodeInternalError, "Unknowing mount name")
	}
	return name[6:], nil
}
