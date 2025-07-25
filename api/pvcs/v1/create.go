package v1

import (
	"educode/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateReq struct {
	g.Meta           `path:"/" method:"post" tags:"Pvcs"`
	PvcName          string `json:"pvcName" v:"required" description:"User-defined"` // User-defined
	LimitGb          uint   `json:"limitGb" v:"required"`
	StorageClassName string `json:"storageClassName" v:"required"`
	AccessMode       string `json:"accessMode" v:"required" dc:"ReadWriteOnce or ReadOnlyMany or ReadWriteMany(need sc support)"`
}

type CreateRes entity.Pvcs
