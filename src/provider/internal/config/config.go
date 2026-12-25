// Package config 提供服务端配置：监听地址、上游 API 网关基址、家庭记忆与天气配置。
//
// 账号体系不本地化：本服务不签令牌、不存密钥，只拿 Authorization 头回查身份云。
package config

import (
	"os"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// Config 是服务端全部配置。
type Config struct {
	Addr              string // 监听地址（QTFOUNDER_ADDR），默认 ":8080"
	APIBaseURL        string // API 网关基址（QTFOUNDER_API_BASE_URL），身份云从这里派生
	FamilyStore       string // 家庭记忆快照路径（QTFOUNDER_FAMILY_STORE），空为纯内存
	WeatherLocation   string // 天气展示地点（QTFOUNDER_WEATHER_LOCATION），默认上海
	WeatherLat        string // 纬度（QTFOUNDER_WEATHER_LAT），默认 31.2304
	WeatherLon        string // 经度（QTFOUNDER_WEATHER_LON），默认 121.4737
	WeatherStore      string // 天气快照路径（QTFOUNDER_WEATHER_STORE），空为纯内存
	WeatherAPIBaseURL string // 天气上游基址（QTFOUNDER_WEATHER_API_BASE_URL），空用 Open-Meteo
}

// Load 从环境变量加载配置，缺失时使用默认值。
func Load() *Config {
	return &Config{
		Addr:              getEnv("QTFOUNDER_ADDR", ":8080"),
		APIBaseURL:        getEnv("QTFOUNDER_API_BASE_URL", "https://api.quanttide.com"),
		FamilyStore:       getEnv("QTFOUNDER_FAMILY_STORE", ""),
		WeatherLocation:   getEnv("QTFOUNDER_WEATHER_LOCATION", "上海"),
		WeatherLat:        getEnv("QTFOUNDER_WEATHER_LAT", "31.2304"),
		WeatherLon:        getEnv("QTFOUNDER_WEATHER_LON", "121.4737"),
		WeatherStore:      getEnv("QTFOUNDER_WEATHER_STORE", ""),
		WeatherAPIBaseURL: getEnv("QTFOUNDER_WEATHER_API_BASE_URL", ""),
	}
}

// AuthBase 身份云上游基址（qtcloud-auth）：唯一上游，别在别处再拼一条地址。
func (c *Config) AuthBase() string { return identity.AuthBaseURL(c.APIBaseURL) }

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
