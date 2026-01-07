package logger

import (
	"os"
	"path/filepath"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

func Init() {
	Log = logrus.New()
	// 设置输出（终端/控制台）
	Log.SetOutput(os.Stdout)
	// 设置日志级别
	Log.SetLevel(logrus.TraceLevel)
	// 设置格式
	Log.SetFormatter(&logrus.TextFormatter{
		TimestampFormat: "2006-01-02 15:04:05", //时间格式
		FullTimestamp:   true,                  // 是否显示完整时间戳
	})
	// 输出到文件
	logDir := "./logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		panic("创建日志目录失败: " + err.Error())
	}
	// 跨平台拼接文件路径，默认win用：\,linux/Mac用：/，结果为：./logs/blog.log
	// O_CREATE：若文件不存在，则自动创建该文件，若已存在，不做任何操作
	// O_WRONLY：只写模式（无法读取）
	// O_APPEND：追加模式，内容追加到文件末尾，而非覆盖原内容
	logFile, err := os.OpenFile(filepath.Join(logDir, "blog.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		Log.SetOutput(logFile)
	}
}

// 封装日志方法
func Info(args ...interface{}) {
	Log.Info(args...)
}

func Error(args ...interface{}) {
	Log.Error(args...)
}

func Debug(args ...interface{}) {
	Log.Debug(args...)
}
