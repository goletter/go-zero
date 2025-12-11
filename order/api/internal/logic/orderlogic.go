// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	order "go-zero/order/rpc/orderclient"
	"go-zero/pkg/response"

	"go-zero/order/api/internal/svc"
	"go-zero/order/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OrderLogic {
	return &OrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OrderLogic) Order(req *types.Request) (resp *response.JsonResponse, err error) {

	res, err := l.svcCtx.OrderRpc.Index(l.ctx, &order.OrderRequest{})
	if err != nil {
		return nil, err
	}

	orderResp := &types.Response{
		Message: res.Name,
		Content: req.Name,
	}

	return response.Json(l.ctx, orderResp), nil
}
