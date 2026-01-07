package config

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

type Config struct {
	Mysql struct {
		DSN string `mapstructure:"dsn"`
	} `mapstructure:"mysql"`
	JWT struct {
		Secret     string        `mapstructure:"secret"`
		ExpireTime time.Duration `mapstructure:"expire_time"`
	} `mapstructure:"jwt"`
	Server struct {
		Port string `mapstructure:"port"`
	} `mapstructure:"server"`
}

// 为Config实现自定义MarshalJSON方法
// 核心是改写JWT.ExpireTime为格式化字符串，其他字段保持默认
func (c Config) MarshalJSON() ([]byte, error) {
	// 定义别名避免递归调用MarshalJSON
	type Alias Config

	// 定义临时结构体，仅覆写JWT字段中的ExpireTime类型
	type CustomJWT struct {
		Secret     string `json:"secret"`
		ExpireTime string `json:"expire_time"` // 改为string类型，存放格式化后的字符串
	}

	// 构建自定义的序列化结构
	return json.Marshal(&struct {
		JWT    CustomJWT `json:"jwt"` // 用自定义的JWT结构替换原结构
		*Alias           // 嵌入原结构体，保留其他字段的默认序列化
	}{
		// 转换ExpireTime为格式化字符串（如24h、1h30m）
		JWT: CustomJWT{
			Secret:     c.JWT.Secret,
			ExpireTime: c.JWT.ExpireTime.String(),
		},
		Alias: (*Alias)(&c), // 关联原结构体，保证Mysql、Server等字段正常序列化
	})
}

var GlobalConfig Config

func Load() {
	// ========== 步骤1：加载基础配置（app.yaml） ==========
	viper.SetConfigName("app")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	err := viper.ReadInConfig()
	if err != nil {
		panic("加载配置文件失败：" + err.Error())
	}

	// ========== 步骤2：加载开发环境配置（app-dev.yaml） ==========
	//viper.SetConfigName("app-dev") // 切换配置文件名
	//if err := viper.MergeInConfig(); err != nil {
	//	// 允许开发配置不存在（比如生产环境不加载），仅打印警告
	//	if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
	//		panic("加载开发配置失败: " + err.Error())
	//	}
	//}
	// ========== 步骤3：解析合并后的配置到结构体 ==========
	err = viper.Unmarshal(&GlobalConfig)
	if err != nil {
		panic("解析配置文件失败：" + err.Error())
	}

	// ========== 步骤4：配置监听（核心新增逻辑） ==========
	// 1. 启动配置监听：监听所有已加载的配置文件变化
	viper.WatchConfig()

	// 2. 配置变化时的回调函数：重新解析配置到 GlobalConfig
	viper.OnConfigChange(func(e fsnotify.Event) {
		fmt.Printf("配置文件更新：%s（操作类型：%s）\n", e.Name, e.Op)
		viper.Unmarshal(&GlobalConfig)
		fmt.Println("配置热重载成功！最新配置：", GlobalConfig)
	})

	fmt.Println("配置加载完成，已启动配置监听")
}
