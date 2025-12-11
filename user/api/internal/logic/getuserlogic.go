// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"encoding/json"
	"go-zero/pkg/response"

	"github.com/zeromicro/go-zero/core/logx"
	"go-zero/user/api/internal/svc"
	"go-zero/user/api/internal/types"
	user "go-zero/user/rpc/userclient"
)

type GetUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserLogic) GetUser() (resp *response.JsonResponse, err error) {
	uid, _ := l.ctx.Value("uid").(json.Number).Int64()

	res, err := l.svcCtx.UserRpc.UserInfo(l.ctx, &user.UserInfoRequest{
		Id: uid,
	})
	if err != nil {
		return nil, err
	}

	userResp := &types.User{
		Id:   res.Id,
		Name: res.Name,
	}

	return response.Json(l.ctx, userResp), nil
}
