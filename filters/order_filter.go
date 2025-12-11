package filters

import (
	"fmt"
	"gorm.io/gorm"
)

type OrderFilter struct {
}

func (f *OrderFilter) Name(db *gorm.DB, q string) *gorm.DB {
	return db.Where("order_no like ?", fmt.Sprintf("%%%s%%", q))
}
