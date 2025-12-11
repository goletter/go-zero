package logic

import (
	"context"
	"go-zero/order/rpc/internal/svc"
	"go-zero/order/rpc/order"

	"github.com/zeromicro/go-zero/core/logx"
)

type IndexLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewIndexLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IndexLogic {
	return &IndexLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *IndexLogic) Index(in *order.OrderRequest) (*order.OrderResponse, error) {

	/*
		var users model.Users
		var count int64
		paginator := r.IndexValidate()

		tx := l.svcCtx.DB.Model(users).Scopes(filters.New(&filters.UserFilter{}, paginator))
		_, count, _ = paginator.Paginate(tx, &users) */

	return &order.OrderResponse{
		Name: "rpc服务",
	}, nil
}
