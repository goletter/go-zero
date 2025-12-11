package logic

import (
	"context"
	"errors"
	"go-zero/model"
	"go-zero/user/rpc/internal/svc"
	"go-zero/user/rpc/user"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginLogic) Login(in *user.LoginRequest) (*user.LoginResponse, error) {
	// 查询用户是否存在
	var newUser model.User
	err := l.svcCtx.DB.Where("mobile = ?", in.Mobile).First(&newUser).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(100, "用户不存在")
	}
	// 判断密码是否正确
	if err = bcrypt.CompareHashAndPassword([]byte(newUser.Password), []byte(in.Password)); err != nil {
		return nil, status.Error(100, "密码错误")
	}

	return &user.LoginResponse{
		Id:     newUser.ID,
		Name:   newUser.Name,
		Mobile: newUser.Mobile,
	}, nil
}
