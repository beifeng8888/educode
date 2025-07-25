// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package forwardauth

import (
	"context"

	"educode/api/forwardauth/v1"
)

type IForwardauthV1 interface {
	Forwardauth(ctx context.Context, req *v1.ForwardauthReq) (res *v1.ForwardauthRes, err error)
}
