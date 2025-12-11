// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"github.com/zeromicro/go-zero/zrpc"
	"go-zero/pkg/init_gorm"
	"go-zero/user/api/internal/config"
	user "go-zero/user/rpc/userclient"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config

	DB *gorm.DB

	UserRpc user.User
}

func NewServiceContext(c config.Config) *ServiceContext {
	db := init_gorm.InitGorm(c.Mysql.DataSource)
	return &ServiceContext{
		Config:  c,
		DB:      db,
		UserRpc: user.NewUser(zrpc.MustNewClient(c.UserRpc)),
	}
}
