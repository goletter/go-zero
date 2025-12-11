package filters

import (
	"fmt"
	"gorm.io/gorm"
)

type UserFilter struct {
}

func (f *UserFilter) Name(db *gorm.DB, q string) *gorm.DB {
	return db.Where("name like ?", fmt.Sprintf("%%%s%%", q))
}
