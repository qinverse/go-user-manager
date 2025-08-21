package model

import (
	"time"
)

type User struct {
	ID        uint64    `gorm:"primary_key" json:"id"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	Email     string    `gorm:"size:100;unique;not null" json:"email"`
	Age       int       `gorm:"not null" json:"age"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// 或者使用较新的方式
func (User) Indexes() map[string][]string {
	return map[string][]string{
		"idx_unique_name_email": {"Name", "Email"}, // 唯一索引
	}
}
