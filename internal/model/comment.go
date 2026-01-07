package model

import "gorm.io/gorm"

type Comment struct {
	gorm.Model
	Content string `gorm:"type:text;not null;comment:评论内容"`
	UserID  uint   `gorm:"not null;index;comment:评论用户ID"`
	PostID  uint   `gorm:"not null;index;comment:所属文章ID"`
	User    User   `gorm:"foreignKey:UserID;references:ID"`
	Post    Post   `gorm:"foreignKey:PostID;references:ID"`
}
