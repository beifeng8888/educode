package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type CreateReq struct {
	g.Meta           `path:"/" method:"post" tags:"Pvcs"`
	PvcName          string `json:"pvcName" description:"User-defined"` // User-defined
	LimitGb          uint   `json:"limitGb"`
	StorageClassName string `json:"storageClassName"`
	AccessMode       string `json:"accessMode"`
}

type CreateRes Pvcs
