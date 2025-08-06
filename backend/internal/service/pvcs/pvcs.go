package pvcs

import (
	"context"

	"educode/internal/dao"
	"educode/internal/dao/k8s"
	"educode/internal/model/do"
	"educode/internal/model/entity"
)

type sPvcs struct{}

func New() IPvcs {
	return &sPvcs{}
}

type CreateMeta struct {
	UserId           string
	PvcName          string
	LimitGb          uint
	StorageClassName string
	// ReadWriteOnce or ReadOnlyMany or ReadWriteMany(need sc support)
	AccessMode string
}

func (s *sPvcs) GetList(ctx context.Context, uid string) ([]entity.Pvcs, error) {
	return k8s.Get().GetPvcList(ctx, uid)
}

func (s *sPvcs) GetOne(ctx context.Context, id string) (pvc *entity.Pvcs, err error) {
	return k8s.Get().GetPvc(ctx, id)
}

func (s *sPvcs) Create(ctx context.Context, cre CreateMeta) (pvc *entity.Pvcs, err error) {
	id, err := dao.Pvcs.InsertPvc(ctx, do.Pvcs{
		UserId:           cre.UserId,
		PvcName:          cre.PvcName,
		LimitGb:          cre.LimitGb,
		StorageClassName: cre.StorageClassName,
		AccessMode:       cre.AccessMode,
	})
	if err != nil {
		return
	}
	pvc, err = dao.Pvcs.GetPvcById(ctx, id)
	if err != nil {
		dao.Pvcs.DeletePvcById(ctx, id)
		pvc = nil
		return
	}
	err = k8s.Get().CreatePvc(ctx, pvc)
	if err != nil {
		dao.Pvcs.DeletePvcById(ctx, id)
		pvc = nil
		return
	}
	return
}

func (s *sPvcs) Delete(ctx context.Context, id string, force bool) (err error) {
	err = dao.Pvcs.DeletePvcById(ctx, id)
	if err != nil && !force {
		return
	}
	err = k8s.Get().DeletePvc(ctx, id)
	return
}
