package pvcs

import (
	"context"
	"educode/internal/model/entity"
)

type IPvcs interface {
	GetList(ctx context.Context, uid uint64) ([]entity.Pvcs, error)
	GetOne(ctx context.Context, id uint64) (pvc *entity.Pvcs, err error)
	Create(ctx context.Context, cre CreateMeta) (pvc *entity.Pvcs, err error)
	Delete(ctx context.Context, id uint64, force bool) (err error)
}
