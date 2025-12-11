package svc

import (
	"go-zero/order/rpc/internal/config"
	"go-zero/pkg/init_gorm"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config

	DB *gorm.DB
}

func NewServiceContext(c config.Config) *ServiceContext {
	db := init_gorm.InitGorm(c.Mysql.DataSource)

	return &ServiceContext{
		Config: c,

		DB: db,
	}
}
