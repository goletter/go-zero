// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"go-zero/pkg/jwtx"
	"go-zero/pkg/response"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"go-zero/user/api/internal/svc"
	"go-zero/user/api/internal/types"
	user "go-zero/user/rpc/userclient"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.AuthReq) (resp *response.JsonResponse, err error) {
	res, err := l.svcCtx.UserRpc.Login(l.ctx, &user.LoginRequest{
		Mobile:   req.Mobile,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}

	now := time.Now().Unix()
	accessExpire := l.svcCtx.Config.Auth.AccessExpire
	accessToken, err := jwtx.GetToken(l.svcCtx.Config.Auth.AccessSecret, now, accessExpire, res.Id)
	if err != nil {
		return nil, err
	}

	authResp := &types.AuthResp{
		Token:  accessToken,
		Expire: strconv.FormatInt(now+accessExpire, 10),
	}

	return response.Json(l.ctx, authResp), nil
}
