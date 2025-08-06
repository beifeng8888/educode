package pvcs

import (
	"context"
	"educode/internal/model/entity"
)

type IPvcs interface {
	GetList(ctx context.Context, uid string) ([]entity.Pvcs, error)
	GetOne(ctx context.Context, id string) (pvc *entity.Pvcs, err error)
	Create(ctx context.Context, cre CreateMeta) (pvc *entity.Pvcs, err error)
	Delete(ctx context.Context, id string, force bool) (err error)
}
