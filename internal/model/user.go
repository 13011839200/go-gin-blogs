package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `gorm:"size:50;not null;uniqueIndex;comment:用户名"`
	Password string `gorm:"size:255;not null;comment:密码哈希"`
	Email    string `gorm:"size:100;uniqueIndex;comment:邮箱"`
	Posts    []Post `gorm:"foreignKey:UserID;references:ID;comment:用户发布的文章"`
}
