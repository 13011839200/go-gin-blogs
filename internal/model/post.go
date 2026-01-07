package model

import "gorm.io/gorm"

type Post struct {
	gorm.Model
	Title    string    `gorm:"size:200;not null;comment:文章标题"`
	Content  string    `gorm:"type:text;not null;comment:文章内容"`
	UserID   uint      `gorm:"not null;index;comment:所属用户ID"`
	User     User      `gorm:"foreignKey:UserID;references:ID"`
	Comments []Comment `gorm:"foreignKey:PostID;references:ID;comment:文章评论"`
}
