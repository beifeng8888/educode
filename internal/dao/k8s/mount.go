package k8s

import (
	"context"
	"educode/internal/consts"
	"educode/internal/model/entity"
	"strconv"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (s *sK8s) GetWorkspaceMount(ctx context.Context, id uint64) ([]entity.WorkspacePvcMounts, error) {
	staClient := s.clientset.AppsV1().StatefulSets(consts.Namespace)
	sta, err := staClient.Get(ctx, Id2workspaceName(id), metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	volumes := sta.Spec.Template.Spec.Volumes
	mount2pvc := make(map[uint64]uint64)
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

func id2mountName(id uint64) string {
	return "mount-" + strconv.Itoa(int(id))
}

func mountName2id(name string) (uint64, error) {
	if len(name) <= 6 || name[:6] != "mount-" {
		return 0, gerror.NewCode(gcode.CodeInternalError, "Unknowing mount name")
	}
	id, err := strconv.Atoi(name[6:])
	return uint64(id), err
}
