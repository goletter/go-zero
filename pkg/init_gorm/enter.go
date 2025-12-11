package init_gorm

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitGorm(MysqlDataSource string) *gorm.DB {
	db, err := gorm.Open(mysql.Open(MysqlDataSource), &gorm.Config{})
	if err != nil {
		// 打印完整错误
		fmt.Println("GORM connection error:", err)

		panic("链接mysql数据库失败， error=" + err.Error())
	}

	return db
}
