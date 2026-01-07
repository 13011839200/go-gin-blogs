package main

import (
	"go-gin-blogs/api/router"
	"go-gin-blogs/config"
	"go-gin-blogs/pkg/db"
	"go-gin-blogs/pkg/logger"
)

func main() {
	// 加载配置
	config.Load()
	// 初始化日志
	logger.Init()
	// 初始化数据库
	db.Init()

	// 初始化路由
	r := router.Init()

	// 启动服务
	logger.Info("服务启动，端口: " + config.GlobalConfig.Server.Port)
	err := r.Run(":" + config.GlobalConfig.Server.Port)
	if err != nil {
		logger.Error("服务启动失败: " + err.Error())
	}
}
