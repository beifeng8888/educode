package pvcs

import (
	"educode/api/pvcs"
	pvcservice "educode/internal/service/pvcs"
)

var (
	s = pvcservice.New()
)

type ControllerV1 struct{}

func NewV1() pvcs.IPvcsV1 {
	return &ControllerV1{}
}
