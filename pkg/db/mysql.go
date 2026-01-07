package db

import (
	"go-gin-blogs/config"
	"go-gin-blogs/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init() {
	// 数据库连接
	db, err := gorm.Open(mysql.Open(config.GlobalConfig.Mysql.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}
	// 自动迁移表
	err = db.AutoMigrate(&model.User{}, &model.Post{}, &model.Comment{})
	if err != nil {
		panic("表迁移失败: " + err.Error())
	}
	DB = db
}
