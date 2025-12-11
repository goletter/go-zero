package model

type User struct {
	ID       int64  `gorm:"primaryKey;type:bigint unsigned" json:"id"`
	Name     string `gorm:"size:20" json:"name"`
	Mobile   string `gorm:"size:20" json:"mobile"`
	Password string `gorm:"size:64" json:"-"`
}

type Users []*User
