package logic

import (
	"context"
	"errors"
	"go-zero/model"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"

	"go-zero/user/rpc/internal/svc"
	"go-zero/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserInfoLogic {
	return &UserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UserInfoLogic) UserInfo(in *user.UserInfoRequest) (*user.UserInfoResponse, error) {
	var newUser model.User
	err := l.svcCtx.DB.Where("id = ?", in.Id).First(&newUser).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(100, "用户不存在")
	}

	return &user.UserInfoResponse{
		Id:   newUser.ID,
		Name: newUser.Name,
	}, nil
}
