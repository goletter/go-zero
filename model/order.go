package model

type Order struct {
	ID      int64  `gorm:"primaryKey;type:bigint unsigned" json:"id"`
	OrderNo string `gorm:"size:20" json:"name"`
}

type Orders []*Order

func (order *Order) Load(preloads map[string][]any, missing ...bool) {
	// helpers.LoadRelations(app.DB, order, preloads, missing...)
}
