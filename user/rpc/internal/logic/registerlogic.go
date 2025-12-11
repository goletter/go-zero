package logic

import (
	"context"
	"go-zero/model"
	"go-zero/user/rpc/internal/svc"
	"go-zero/user/rpc/user"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/status"
	"gorm.io/gorm/clause"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *user.RegisterRequest) (*user.RegisterResponse, error) {
	err := l.svcCtx.DB.Where("mobile = ?", in.Mobile).First(&model.User{}).Error
	if err == nil {
		return nil, status.Error(100, "该用户已存在")
	}
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	newUser := model.User{
		Name:     in.Name,
		Mobile:   in.Mobile,
		Password: string(hashedPassword),
	}
	result := l.svcCtx.DB.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where(model.User{Mobile: newUser.Mobile}).
		Attrs(&newUser).
		FirstOrCreate(&newUser)

	if result.RowsAffected > 0 {
		return &user.RegisterResponse{
			Id:     newUser.ID,
			Name:   newUser.Name,
			Mobile: newUser.Mobile,
		}, nil
	}
	return nil, status.Error(500, err.Error())
}
