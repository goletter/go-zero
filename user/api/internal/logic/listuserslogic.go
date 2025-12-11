// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"go-zero/filters"
	"go-zero/model"
	"go-zero/pkg/response"
	"go-zero/user/api/internal/svc"
	"go-zero/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListUsersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListUsersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUsersLogic {
	return &ListUsersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListUsersLogic) ListUsers(req *types.ListReq) (resp *response.JsonResponse, err error) {
	var users model.Users
	var count int64
	tx := l.svcCtx.DB.Model(users).Scopes(filters.New(&filters.UserFilter{}, req))
	_, count, _ = req.Paginate(tx, &users)

	return response.Json(l.ctx, users, count), nil
}
