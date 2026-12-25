// Package config 提供服务端配置：监听地址、上游 API 网关基址、持久层与天气配置。
//
// 环境变量读取走 quanttide-core-toolkit 的 config.Env（不各自写 getEnv）；
// 账号体系不本地化：本服务不签令牌、不存密钥，只拿 Authorization 头回查身份云。
package config

import (
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	coreconfig "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/config"
)

// Config 是服务端全部配置。
type Config struct {
	Addr       string // 监听地址（QTFOUNDER_ADDR），默认 ":8080"
	APIBaseURL string // API 网关基址（QTFOUNDER_API_BASE_URL），身份云从这里派生

	// 持久层：memory（默认，纯内存）| file（本地目录）| oss（生产，对象存储）
	// file 的 StorePath 是本地目录，oss 的桶名取 OSSBucket（照 qtcloud-course 惯例）。
	StoreDriver string // QTFOUNDER_STORE
	StorePath   string // QTFOUNDER_STORE_PATH，file 驱动目录，默认 "data"

	OSSEndpoint        string // QTFOUNDER_OSS_ENDPOINT，默认 oss-cn-hangzhou.aliyuncs.com
	OSSBucket          string // QTFOUNDER_OSS_BUCKET，oss 驱动必需
	OSSAccessKeyID     string // QTFOUNDER_OSS_ACCESS_KEY_ID，oss 驱动必需
	OSSAccessKeySecret string // QTFOUNDER_OSS_ACCESS_KEY_SECRET，oss 驱动必需

	WeatherLocation   string // 天气展示地点（QTFOUNDER_WEATHER_LOCATION），默认上海
	WeatherLat        string // 纬度（QTFOUNDER_WEATHER_LAT），默认 31.2304
	WeatherLon        string // 经度（QTFOUNDER_WEATHER_LON），默认 121.4737
	WeatherAPIBaseURL string // 天气上游基址（QTFOUNDER_WEATHER_API_BASE_URL），空用 Open-Meteo
}

// Load 从环境变量加载配置，缺失时使用默认值。
func Load() *Config {
	env := coreconfig.OS()
	return &Config{
		Addr:               env.String("QTFOUNDER_ADDR", ":8080"),
		APIBaseURL:         env.BaseURL("QTFOUNDER_API_BASE_URL", "https://api.quanttide.com"),
		StoreDriver:        env.String("QTFOUNDER_STORE", "memory"),
		StorePath:          env.String("QTFOUNDER_STORE_PATH", "data"),
		OSSEndpoint:        env.String("QTFOUNDER_OSS_ENDPOINT", "oss-cn-hangzhou.aliyuncs.com"),
		OSSBucket:          env.String("QTFOUNDER_OSS_BUCKET", ""),
		OSSAccessKeyID:     env.String("QTFOUNDER_OSS_ACCESS_KEY_ID", ""),
		OSSAccessKeySecret: env.String("QTFOUNDER_OSS_ACCESS_KEY_SECRET", ""),
		WeatherLocation:    env.String("QTFOUNDER_WEATHER_LOCATION", "上海"),
		WeatherLat:         env.String("QTFOUNDER_WEATHER_LAT", "31.2304"),
		WeatherLon:         env.String("QTFOUNDER_WEATHER_LON", "121.4737"),
		WeatherAPIBaseURL:  env.String("QTFOUNDER_WEATHER_API_BASE_URL", ""),
	}
}

// AuthBase 身份云上游基址（qtcloud-auth）：唯一上游，别在别处再拼一条地址。
func (c *Config) AuthBase() string { return identity.AuthBaseURL(c.APIBaseURL) }
