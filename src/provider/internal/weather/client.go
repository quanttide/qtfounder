package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultBaseURL     = "https://api.open-meteo.com"
	defaultHTTPTimeout = 5 * time.Second
)

// Client 调 Open-Meteo（免密钥）取当天天气。
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/")}
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: defaultHTTPTimeout}
}

type forecastResponse struct {
	Daily struct {
		Time                     []string   `json:"time"`
		Temperature2mMax         []*float64 `json:"temperature_2m_max"`
		Temperature2mMin         []*float64 `json:"temperature_2m_min"`
		PrecipitationProbability []*float64 `json:"precipitation_probability_max"`
		WindSpeed10mMax          []*float64 `json:"wind_speed_10m_max"`
		UVIndexMax               []*float64 `json:"uv_index_max"`
		WeatherCode              []*int     `json:"weather_code"`
	} `json:"daily"`
}

// Forecast 取当日天气：Open-Meteo daily 六项指标，按 Asia/Shanghai 时区取一天。
// 上游任何一项缺字段都按失败处理，不拿零值冒充天气。
func (c *Client) Forecast(ctx context.Context, lat, lon string) (Forecast, error) {
	q := url.Values{}
	q.Set("latitude", lat)
	q.Set("longitude", lon)
	q.Set("daily", "temperature_2m_max,temperature_2m_min,precipitation_probability_max,wind_speed_10m_max,uv_index_max,weather_code")
	q.Set("timezone", "Asia/Shanghai")
	q.Set("forecast_days", "1")
	endpoint := c.BaseURL + "/v1/forecast?" + q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Forecast{}, fmt.Errorf("weather: 构造请求失败: %w", err)
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return Forecast{}, fmt.Errorf("weather: 上游请求失败: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Forecast{}, fmt.Errorf("weather: 读取上游响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return Forecast{}, fmt.Errorf("weather: 上游返回 %d", resp.StatusCode)
	}
	var raw forecastResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return Forecast{}, fmt.Errorf("weather: 上游响应不是合法 JSON: %w", err)
	}
	if len(raw.Daily.Time) == 0 {
		return Forecast{}, fmt.Errorf("weather: 上游响应缺 time")
	}
	tempMax, ok := firstFloat(raw.Daily.Temperature2mMax)
	if !ok {
		return Forecast{}, fmt.Errorf("weather: 上游响应缺 temperature_2m_max")
	}
	tempMin, ok := firstFloat(raw.Daily.Temperature2mMin)
	if !ok {
		return Forecast{}, fmt.Errorf("weather: 上游响应缺 temperature_2m_min")
	}
	precip, ok := firstFloat(raw.Daily.PrecipitationProbability)
	if !ok {
		return Forecast{}, fmt.Errorf("weather: 上游响应缺 precipitation_probability_max")
	}
	wind, ok := firstFloat(raw.Daily.WindSpeed10mMax)
	if !ok {
		return Forecast{}, fmt.Errorf("weather: 上游响应缺 wind_speed_10m_max")
	}
	uv, ok := firstFloat(raw.Daily.UVIndexMax)
	if !ok {
		return Forecast{}, fmt.Errorf("weather: 上游响应缺 uv_index_max")
	}
	code, ok := firstInt(raw.Daily.WeatherCode)
	if !ok {
		return Forecast{}, fmt.Errorf("weather: 上游响应缺 weather_code")
	}

	daily := Daily{
		TempMin:                  tempMin,
		TempMax:                  tempMax,
		PrecipitationProbability: precip,
		WindSpeedMax:             wind,
		UVIndexMax:               uv,
		WeatherCode:              code,
		Description:              describeWeather(code),
	}
	return Forecast{Date: raw.Daily.Time[0], Daily: daily}, nil
}

func firstFloat(vals []*float64) (float64, bool) {
	if len(vals) == 0 || vals[0] == nil {
		return 0, false
	}
	return *vals[0], true
}

func firstInt(vals []*int) (int, bool) {
	if len(vals) == 0 || vals[0] == nil {
		return 0, false
	}
	return *vals[0], true
}

// describeWeather 把 WMO 天气代码折算成中文短句。
func describeWeather(code int) string {
	switch {
	case code == 0:
		return "晴"
	case code == 1:
		return "晴间多云"
	case code == 2:
		return "多云"
	case code == 3:
		return "阴"
	case code == 45 || code == 48:
		return "雾"
	case code >= 51 && code <= 57:
		return "毛毛雨"
	case code >= 61 && code <= 67:
		return "雨"
	case code >= 71 && code <= 77:
		return "雪"
	case code >= 80 && code <= 82:
		return "阵雨"
	case code == 85 || code == 86:
		return "阵雪"
	case code >= 95:
		return "雷阵雨"
	default:
		return "未知天气"
	}
}
